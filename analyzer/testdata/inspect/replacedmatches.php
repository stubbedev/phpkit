<?php

namespace Inspect\ReplacedMatches;

/** @param array{string, string} $matches */
function expanded(array $matches): string
{
    return $matches[1];
}

function named(string $pattern, string $text): ?string
{
    preg_replace_callback('/\{([^\}]+)\}/', static function (array $matches): string {
        $all = $matches;

        return expanded($matches);
    }, $text);
    preg_replace_callback('/(\d+)(x)?/', fn (array $m): string => $m[1] . ($m[2] ?? ''), $text);
    preg_replace_callback('/(\d+)(x)?/', function (array $m): string {
        $offsets = $m;

        return '';
    }, $text, -1, $count, PREG_OFFSET_CAPTURE);

    return preg_replace_callback($pattern, function ($m): string {
        $unknown = $m;

        return $m[0];
    }, $text);
}
