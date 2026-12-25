<?php

use Brick\Math\BigNumber;
use Brick\Math\Exception\NumberFormatException;

$written = static function (int $length) use (&$written): \Generator {
    yield '';
    if ($length === 0) {
        return;
    }
    foreach (['+', '-', '0', '7', '/', '.', 'e', 'a', "\n", "\0"] as $first) {
        foreach ($written($length - 1) as $rest) {
            yield $first . $rest;
        }
    }
};
$constant = static fn(string $name): string => (new \ReflectionClassConstant(BigNumber::class, $name))->getValue();
$rational = $constant('PARSE_REGEXP_RATIONAL');
$numerical = $constant('PARSE_REGEXP_NUMERICAL');
$digits = static fn(?string $text): bool => $text !== null && $text !== '' && strspn($text, '0123456789') === strlen($text);
$parsed = 0;
foreach ($written(5) as $value) {
    if (preg_match(str_contains($value, '/') ? $rational : $numerical, $value, $matches, PREG_UNMATCHED_AS_NULL) !== 1) {
        continue;
    }
    if (!in_array($matches['sign'], [null, '+', '-'], true)) {
        return false;
    }
    if (str_contains($value, '/')) {
        if (!$digits($matches['numerator']) || !$digits($matches['denominator'])) {
            return false;
        }
    } elseif (isset($matches['integral']) || isset($matches['fractional'])) {
        if (!$digits($matches['integral'] ?? '0') || !$digits($matches['fractional'] ?? '0')) {
            return false;
        }
    }
    try {
        BigNumber::of($value);
        ++$parsed;
    } catch (NumberFormatException|\Brick\Math\Exception\DivisionByZeroException) {
    }
}

return $parsed > 100 && (new \ReflectionMethod(BigNumber::class, 'cleanUp'))->isPrivate();
