<?php

namespace ConditionalCallables;

class Matcher
{
    /**
     * @param ($flags is PREG_OFFSET_CAPTURE ? (callable(array<int|string, array{string|null, int<-1, max>}>): string) : callable(array<int|string, string|null>): string) $replacement
     * @param int-mask<PREG_UNMATCHED_AS_NULL|PREG_OFFSET_CAPTURE> $flags
     */
    public static function replace(string $pattern, callable $replacement, string $subject, int $flags = 0): string
    {
        return $pattern . $subject;
    }

    /**
     * @param ($flags is PREG_OFFSET_CAPTURE ? (array<string, callable(array<int|string, array{string|null, int<-1, max>}>): string>) : array<string, callable(array<int|string, string|null>): string>) $patterns
     * @param int-mask<PREG_UNMATCHED_AS_NULL|PREG_OFFSET_CAPTURE> $flags
     */
    public static function replaceEach(array $patterns, string $subject, int $flags = 0): string
    {
        return $subject;
    }
}

function shown(int $x): void
{
}

/** @param array<string|null> $matches */
function first(array $matches): string
{
    return $matches[0] ?? '';
}

/** @param array<string> $matches */
function strict(array $matches): string
{
    return $matches[0];
}

/** @param 0|256 $flags */
function calls(string $s, int $flags): void
{
    Matcher::replace('{a}', function ($m) { shown($m); return 'x'; }, $s);
    Matcher::replace('{a}', fn (array $m): string => $m[1], $s);
    Matcher::replace('{a}', fn (array $m): string => $m[1] ?? '', $s);
    Matcher::replace('{a}', function (array $m): string { shown($m); return (string) $m[1][0]; }, $s, PREG_OFFSET_CAPTURE);
    Matcher::replace(flags: PREG_OFFSET_CAPTURE, subject: $s, replacement: function ($m) { shown($m); return 'x'; }, pattern: '{a}');
    Matcher::replace('{a}', function ($m) { shown($m); return 'x'; }, $s, $flags);
    Matcher::replace('{a}', function (int $m) { return 'x'; }, $s);
    Matcher::replace('{a}', first(...), $s);
    Matcher::replace('{a}', strict(...), $s);
    Matcher::replaceEach(['{a}' => function ($m) { shown($m); return 'x'; }], $s);
    Matcher::replaceEach(['{a}' => fn (array $m): string => $m[0]], $s);
    Matcher::replaceEach(['{a}' => fn (array $m): string => $m[0] ?? ''], $s);
    Matcher::replaceEach(['{a}' => function ($m) { shown($m); return 'x'; }], $s, PREG_OFFSET_CAPTURE);
}

/** @param (callable(int): string)|(callable(string, bool): string) $either */
function either(callable $either): void
{
}

function unions(): void
{
    either(function ($x, $y) { shown($x); shown($y); return 'x'; });
    either(fn ($x) => 'x');
}
