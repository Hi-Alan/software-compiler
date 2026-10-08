<?php
namespace Illuminate\Validation {
    final class ValidationException extends \RuntimeException {
        public static function withMessages(array $messages): self {
            return new self(json_encode($messages));
        }
    }
}
namespace {
    require $argv[1];
    use App\Services\NumericInput;
    $cases = [
        ['90071992547409.93', 100, 'half_up', 9007199254740993],
        ['-1.235', 100, 'half_up', -124],
        ['-1.225', 100, 'half_even', -122],
        ['1.245', 100, 'half_even', 124],
        ['1.235', 100, 'half_down', 123],
        ['-1.231', 100, 'toward_zero', -123],
        ['-1.231', 100, 'away_from_zero', -124],
        ['-1.231', 100, 'floor', -124],
        ['1.231', 100, 'ceiling', 124],
        ['1.005e2', 100, 'half_up', 10050],
        ['92233720368547758.07', 100, 'half_up', PHP_INT_MAX],
        ['-92233720368547758.08', 100, 'half_up', PHP_INT_MIN],
    ];
    foreach ($cases as [$input, $factor, $mode, $expected]) {
        $actual = NumericInput::narrow($input, $factor, $mode, 'amount');
        if ($actual !== $expected) {
            throw new \RuntimeException("$input/$mode: $actual != $expected");
        }
    }
    foreach (['92233720368547758.08', '-92233720368547758.09', 'not-number', '1e1001'] as $invalid) {
        try {
            NumericInput::narrow($invalid, 100, 'half_up', 'amount');
            throw new \RuntimeException("Accepted invalid input $invalid");
        } catch (\Illuminate\Validation\ValidationException $expected) {}
    }
    try { NumericInput::narrow('1.25', 12, 'half_up', 'amount'); throw new \RuntimeException('Non-power scale accepted'); }
    catch (\LogicException $expected) {}
    try { NumericInput::narrow(90071992547409.93, 100, 'half_up', 'amount'); throw new \RuntimeException('Unsafe float accepted'); }
    catch (\Illuminate\Validation\ValidationException $expected) {}
    echo "NumericInput: 18 cases passed\n";
}
