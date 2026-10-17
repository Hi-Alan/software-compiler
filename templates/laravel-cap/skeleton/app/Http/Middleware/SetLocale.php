<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

/**
 * Locale negotiation (RFC-0007 §11.8, laravel-cap).
 *
 * Accept-Language is matched against the application language list the
 * compiler generated in config/scc_i18n.php. A request that matches no
 * declared language falls back to the source language — never to an
 * arbitrary framework default, because the source language is the one
 * fallback target the BIR declares (§11.3).
 *
 * Matching is exact first, then by primary subtag (en-US -> en), which is the
 * behaviour sc-mini's Negotiate had and the one a browser's header expects.
 * An application that declares no locales has no config file; the middleware
 * then leaves the framework's configured locale untouched.
 */
class SetLocale
{
    public function handle(Request $request, Closure $next): Response
    {
        $supported = config('scc_i18n.locales', []);
        if (is_array($supported) && $supported !== []) {
            $fallback = (string) config('scc_i18n.source', config('app.fallback_locale', 'en'));
            // The per-locale fallback of §11.5 C2 is the translator's own:
            // a key absent from the negotiated locale is looked up in the
            // source language, never in whatever the framework default
            // happens to be. Both sides must agree on the same one locale,
            // so the fallback is set from the same config the negotiation
            // reads.
            app()->setFallbackLocale($fallback);
            app()->setLocale($this->negotiate($request->header('Accept-Language'), $supported, $fallback));
        }

        return $next($request);
    }

    /**
     * @param  list<string>  $supported
     */
    private function negotiate(?string $header, array $supported, string $fallback): string
    {
        if ($header === null || trim($header) === '') {
            return $fallback;
        }

        $ranges = [];
        foreach (explode(',', $header) as $part) {
            $bits = explode(';', trim($part));
            $tag = trim($bits[0]);
            if ($tag === '') {
                continue;
            }
            $q = 1.0;
            foreach (array_slice($bits, 1) as $param) {
                if (preg_match('/^\s*q\s*=\s*([0-9.]+)\s*$/', $param, $m)) {
                    $q = (float) $m[1];
                }
            }
            $ranges[] = [$tag, $q];
        }

        usort($ranges, static fn (array $a, array $b): int => $b[1] <=> $a[1]);

        foreach ($ranges as [$tag]) {
            if (in_array($tag, $supported, true)) {
                return $tag;
            }
            $primary = strtolower(explode('-', str_replace('_', '-', $tag))[0]);
            foreach ($supported as $candidate) {
                if (strtolower(explode('-', str_replace('_', '-', $candidate))[0]) === $primary) {
                    return $candidate;
                }
            }
        }

        return $fallback;
    }
}
