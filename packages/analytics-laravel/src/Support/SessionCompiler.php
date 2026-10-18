<?php

declare(strict_types=1);

namespace SoftwareCompiler\AnalyticsLaravel\Support;

use SoftwareCompiler\AnalyticsLaravel\Exceptions\CompilerUnavailableException;
use SoftwareCompiler\AnalyticsLaravel\Exceptions\SessionCompileException;

/**
 * The session seam: one analysis spec in, one statement out.
 *
 * D-36 #1 puts a released compiler program between the request and the SQL:
 * the host routes, authorizes, binds, executes, zero-fills and projects; the
 * program turns a session spec into SQL, a column list and the predicate holes
 * the statement still carries. This class is the host's side of that seam and
 * nothing more — it does not parse a spec, does not decide what a query means,
 * and does not touch the statement's text.
 *
 * # Why a separate process and not a PHP translation
 *
 * The analysis lowering is 1.3k lines of Go that already owns the resolved
 * table names, the aggregate vocabulary, the window arithmetic and the
 * authorization pass. Reimplementing any part of it in PHP would be a second
 * compiler, and the two would answer the same spec differently the first time
 * either changed (D-36 reopening condition 1). So the host asks the program that
 * `scc` is built from, and the program's answer is byte-identical to what the
 * build path writes to `sql/<id>.<dialect>.sql`.
 *
 * # What it is NOT allowed to become
 *
 * A place where SQL is assembled, edited, or "fixed up". The statement is
 * passed to the runner verbatim; the only text this package ever changes is the
 * substitution of `:scc_auth_<n>` (SlotFiller) — the hole the compiler left for
 * exactly that purpose.
 */
final class SessionCompiler
{
    public function __construct(private readonly array $config) {}

    /**
     * Compiles one session spec for one subject and dialect.
     *
     * @param array<string, mixed> $spec the session document (analysis.yaml shape)
     * @return array{query: array<string, mixed>, sql: string, slots: list<array<string, mixed>>, tables: array<string, string>}
     *
     * @throws CompilerUnavailableException when no compiler program is configured
     * @throws SessionCompileException when the program refuses, dies, or answers a shape this host cannot run
     */
    public function compile(array $spec, string $subject, string $dialect): array
    {
        $request = json_encode([
            'version' => $this->protocolVersion(),
            'subject' => $subject,
            'dialect' => $dialect,
            'spec' => $spec,
        ], JSON_UNESCAPED_UNICODE | JSON_UNESCAPED_SLASHES);

        if ($request === false) {
            throw new SessionCompileException(
                'invalid_spec',
                'The session spec could not be encoded for the compiler: '.json_last_error_msg(),
                400,
            );
        }

        [$exit, $stdout, $stderr] = $this->invoke($request);

        $decoded = json_decode($stdout, true);

        if (! is_array($decoded)) {
            // A program that printed no envelope is a deployment fault, not a
            // refusal: there is nothing for a client to correct.
            throw new SessionCompileException(
                'compiler_failed',
                "The analytics compiler exited with status [{$exit}] without a JSON answer.",
                500,
                ['stderr' => self::tail($stderr)],
            );
        }

        if (isset($decoded['error']) && is_array($decoded['error'])) {
            throw SessionCompileException::fromEnvelope($decoded['error']);
        }

        return self::statementOf($decoded, $stdout);
    }

    /**
     * Reads the statement out of a successful envelope.
     *
     * The four members are checked rather than assumed because this is a
     * process boundary: a program built from a different protocol version is
     * exactly the kind of peer that can answer a shape this host would then
     * execute wrongly. A missing `sql` is a failure, never "run nothing".
     *
     * @param array<string, mixed> $answer
     * @return array{query: array<string, mixed>, sql: string, slots: list<array<string, mixed>>, tables: array<string, string>}
     */
    private static function statementOf(array $answer, string $stdout): array
    {
        $statement = $answer['statement'] ?? null;

        $sql = is_array($statement) ? ($statement['sql'] ?? null) : null;
        $query = is_array($statement) ? ($statement['query'] ?? null) : null;

        if (! is_string($sql) || $sql === '' || ! is_array($query)) {
            throw new SessionCompileException(
                'compiler_failed',
                'The analytics compiler answered without a statement (sql + query).',
                500,
                ['answer' => self::tail($stdout)],
            );
        }

        $slots = [];
        $declared = is_array($statement['slots'] ?? null) ? $statement['slots'] : [];
        foreach ($declared as $slot) {
            if (is_array($slot)) {
                $slots[] = $slot;
            }
        }

        // The entity → physical table map for the holes. The committed
        // projection only knows entities the BUILD scanned; a session query may
        // reach one it never did, and without this map the host would refuse a
        // statement the compiler had just accepted.
        $tables = [];
        $scans = is_array($statement['scan_tables'] ?? null) ? $statement['scan_tables'] : [];
        foreach ($scans as $scan) {
            $entity = is_array($scan) ? ($scan['entity'] ?? null) : null;
            $table = is_array($scan) ? ($scan['table'] ?? null) : null;
            if (is_string($entity) && $entity !== '' && is_string($table) && $table !== '') {
                $tables[$entity] = $table;
            }
        }

        return ['query' => $query, 'sql' => $sql, 'slots' => $slots, 'tables' => $tables];
    }

    /**
     * Runs the compiler program with the request on stdin and collects its
     * answer.
     *
     * The command is an ARGUMENT ARRAY, not a shell string: proc_open executes
     * it without a shell, so no part of a spec — which is author-supplied — can
     * ever reach a command line. The spec travels on stdin, which is the
     * contract's own channel (D-36 #1).
     *
     * @return array{0: int, 1: string, 2: string} exit status, stdout, stderr
     */
    private function invoke(string $request): array
    {
        $binary = $this->binary();

        $command = array_merge([$binary], $this->arguments());

        $descriptors = [0 => ['pipe', 'r'], 1 => ['pipe', 'w'], 2 => ['pipe', 'w']];

        $process = @proc_open($command, $descriptors, $pipes);
        if (! is_resource($process)) {
            throw new CompilerUnavailableException($binary, 'the process could not be started');
        }

        fwrite($pipes[0], $request);
        fclose($pipes[0]);

        [$stdout, $stderr] = $this->drain($process, $pipes);

        $exit = proc_close($process);

        return [$exit, $stdout, $stderr];
    }

    /**
     * Reads both output streams until EOF or the configured deadline.
     *
     * A blocking read would let one wedged compiler hold a request worker
     * forever, so the deadline is enforced here rather than left to the host's
     * PHP `max_execution_time` (which cannot interrupt a blocking stream read
     * reliably). A timeout is a 504-class refusal: the request was fine, the
     * deployment's compiler did not answer.
     *
     * @param resource $process
     * @param array<int, resource> $pipes
     * @return array{0: string, 1: string}
     */
    private function drain($process, array $pipes): array
    {
        $stdout = '';
        $stderr = '';
        $open = [1 => $pipes[1], 2 => $pipes[2]];
        $deadline = microtime(true) + $this->timeout();

        while ($open !== []) {
            $read = array_values($open);
            $write = null;
            $except = null;

            $remaining = $deadline - microtime(true);
            if ($remaining <= 0) {
                proc_terminate($process, 9);
                foreach ($open as $stream) {
                    fclose($stream);
                }

                throw new SessionCompileException(
                    'compiler_timeout',
                    'The analytics compiler did not answer within '.$this->timeout().' second(s).',
                    504,
                    ['stderr' => self::tail($stderr)],
                );
            }

            $seconds = (int) floor($remaining);
            // Truncation, not rounding: micros must stay below 1e6 or
            // stream_select rejects the pair. floor() above already keeps the
            // fraction below one second, and the cast keeps it below a million.
            $micros = (int) (($remaining - $seconds) * 1000000);

            $ready = @stream_select($read, $write, $except, $seconds, $micros);
            if ($ready === false) {
                // The streams are no longer selectable (child gone); stop
                // waiting and let proc_close report the status.
                break;
            }

            foreach ($read as $stream) {
                $chunk = fread($stream, 65536);
                $index = array_search($stream, $open, true);

                if ($chunk === false || ($chunk === '' && feof($stream))) {
                    if ($index !== false) {
                        fclose($open[$index]);
                        unset($open[$index]);
                    }
                    continue;
                }

                if ($index === 1) {
                    $stdout .= $chunk;
                } else {
                    $stderr .= $chunk;
                }
            }
        }

        if ($stderr !== '') {
            // The program writes its refusals to stdout by contract; stderr is
            // therefore diagnostics for the operator, never a result.
            error_log('analytics compiler: '.self::tail($stderr));
        }

        return [$stdout, $stderr];
    }

    /** @return list<string> */
    private function arguments(): array
    {
        $arguments = [
            '-app='.$this->appPath(),
            '-templates='.$this->templatesPath(),
        ];

        $backend = $this->config['backend'] ?? '';
        if (is_string($backend) && $backend !== '') {
            $arguments[] = '-backend='.$backend;
        }

        return $arguments;
    }

    private function binary(): string
    {
        $binary = $this->config['binary'] ?? null;

        if (! is_string($binary) || $binary === '') {
            throw new CompilerUnavailableException(
                '(unset)',
                'analytics.compiler.binary is not configured; the session path needs the released compiler program',
            );
        }
        if (! is_file($binary) || ! is_executable($binary)) {
            throw new CompilerUnavailableException($binary, 'not an executable file');
        }

        return $binary;
    }

    private function appPath(): string
    {
        return $this->required('app_path');
    }

    private function templatesPath(): string
    {
        $path = $this->config['templates_path'] ?? 'templates';

        return is_string($path) && $path !== '' ? $path : 'templates';
    }

    private function protocolVersion(): string
    {
        $version = $this->config['protocol_version'] ?? '1';

        return is_string($version) && $version !== '' ? $version : '1';
    }

    private function timeout(): int
    {
        $timeout = $this->config['timeout'] ?? 10;

        return is_int($timeout) && $timeout > 0 ? $timeout : 10;
    }

    private function required(string $key): string
    {
        $value = $this->config[$key] ?? null;

        if (! is_string($value) || $value === '') {
            throw new CompilerUnavailableException(
                '(unset)',
                "analytics.compiler.{$key} is not configured; the session path needs the application the compiler reads",
            );
        }

        return $value;
    }

    /**
     * The last part of a stream, for an error context. Full protocol output is
     * not echoed into a response body — it can carry physical names the catalog
     * must never leak — so only the tail is kept, and only as a diagnostic.
     */
    private static function tail(string $text): string
    {
        $text = trim($text);
        if ($text === '') {
            return '';
        }

        return strlen($text) <= 500 ? $text : '…'.substr($text, -500);
    }
}
