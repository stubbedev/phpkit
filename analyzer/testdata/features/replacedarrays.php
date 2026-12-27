<?php

namespace Features\ReplacedArrays;

use function PHPStan\dumpType;

/**
 * @param array<string, string> $all
 * @param string|array<string, string> $either
 * @param callable(array<string>): string $by
 */
function replaced(array $all, $either, string $text, callable $by): void
{
    dumpType(preg_replace('/a/', 'b', $all));
    dumpType(preg_replace_callback('/a/', $by, $all));
    dumpType(preg_filter('/a/', 'b', $all));
    dumpType(preg_replace_callback_array(['/a/' => $by], $all));
    dumpType(preg_replace('/a/', 'b', $either));
    dumpType(preg_replace_callback('/a/', $by, $either));
    dumpType(preg_filter('/a/', 'b', $either));
    dumpType(preg_replace_callback_array(['/a/' => $by], $either));
    dumpType(preg_replace('/a/', 'b', $text));
    dumpType(preg_filter('/a/', 'b', $text));
    dumpType(preg_replace_callback_array(['/a/' => $by], $text));
}
