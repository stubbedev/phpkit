<?php

declare(strict_types=1);

namespace App\IndexBounds;

final class Tokens
{
    /** @var list<string> */
    private array $all = [];

    /** @var list<string> */
    private static array $shared = [];

    public function joined(): string
    {
        $text = '';
        $most = count($this->all);
        for ($i = 0; $i < $most; $i++) {
            $text .= $this->upper($this->all[$i]);
        }
        return $text;
    }

    public function shortened(): string
    {
        $text = '';
        $most = count($this->all);
        for ($i = 0; $i < $most; $i++) {
            $this->shorten();
            $text .= $this->all[$i];
        }
        return $text;
    }

    public function sharedShortened(): string
    {
        $text = '';
        $most = count(self::$shared);
        self::clear();
        for ($i = 0; $i < $most; $i++) {
            $text .= self::$shared[$i];
        }
        return $text;
    }

    public function ofOther(self $other): string
    {
        $most = count($this->all);
        $other->all = [];
        return $most > 0 ? $this->all[$most - 1] : '';
    }

    private function upper(string $text): string
    {
        return strtoupper($text);
    }

    private function shorten(): void
    {
        array_pop($this->all);
    }

    private static function clear(): void
    {
        self::$shared = [];
    }
}

/** @param list<string> $all */
function forwards(array $all): string
{
    $text = '';
    for ($i = 0, $most = count($all); $i < $most; $i++) {
        $text .= $all[$i];
    }
    return $text;
}

/** @param list<string> $all */
function withNext(array $all): string
{
    $text = '';
    $most = count($all);
    for ($i = 0; $i < $most - 1; ++$i) {
        $text .= $all[$i] . $all[$i + 1];
    }
    for ($i = 1; $i < $most; ++$i) {
        $text .= $all[$i - 1];
        if ($i + 1 < $most) {
            $text .= $all[$i + 1];
        }
    }
    return $text;
}

/** @param list<string> $all */
function backwards(array $all): string
{
    $text = '';
    for ($i = count($all) - 1; $i >= 0; $i--) {
        $text .= $all[$i];
    }
    $i = count($all);
    while (--$i >= 0) {
        $text .= $all[$i];
    }
    $i = count($all);
    while ($i--) {
        $text .= $all[$i];
    }
    return $text;
}

/** @param list<string> $all */
function edges(array $all): string
{
    if ($all === []) {
        return '';
    }
    $last = count($all) - 1;
    return $all[$last] . $all[count($all) - 1] . (count($all) > 2 ? $all[2] : '');
}

/** @param list<string> $all */
function guarded(array $all, int $i): string
{
    if ($i < 0 || $i >= count($all)) {
        return '';
    }
    return $all[$i];
}

function characters(string $text): string
{
    $reversed = '';
    for ($i = 0, $length = strlen($text); $i < $length; $i++) {
        $reversed = $text[$i] . $reversed;
    }
    return $reversed;
}

/** @param list<string> $all */
function written(array $all): string
{
    $text = '';
    $most = count($all);
    array_pop($all);
    for ($i = 0; $i < $most; $i++) {
        $text .= $all[$i];
    }
    return $text;
}

/** @param list<string> $all */
function unsetLast(array $all): string
{
    $most = count($all);
    if ($most === 0) {
        return '';
    }
    unset($all[$most - 1]);
    return $all[$most - 1];
}

/** @param list<string> $all */
function limitRaised(array $all): string
{
    $text = '';
    $most = count($all);
    $most++;
    for ($i = 0; $i < $most; $i++) {
        $text .= $all[$i];
    }
    return $text;
}

/** @param list<string> $all */
function indexRaised(array $all, int $by): string
{
    $text = '';
    $most = count($all);
    for ($i = 0; $i < $most; $i++) {
        $i += abs($by);
        $text .= $all[$i];
    }
    return $text;
}

/** @param list<string> $all */
function referred(array $all): string
{
    $most = count($all);
    $i = 0;
    $index = &$i;
    if ($i < $most) {
        $index = 100;
        return $all[$i];
    }
    return '';
}

/** @param list<string> $all */
function capturedByReference(array $all): string
{
    $text = '';
    $most = count($all);
    $clear = function () use (&$all): void {
        $all = [];
    };
    for ($i = 0; $i < $most; $i++) {
        $clear();
        $text .= $all[$i];
    }
    return $text;
}

/** @param array<int, string> $all */
function noList(array $all): string
{
    $text = '';
    $most = count($all);
    for ($i = 0; $i < $most; $i++) {
        $text .= $all[$i];
    }
    return $text;
}

/**
 * @param list<string> $all
 * @param list<string> $others
 */
function ofOther(array $all, array $others): string
{
    $text = '';
    $most = count($all);
    for ($i = 0; $i < $most; $i++) {
        $text .= $others[$i];
    }
    return $text;
}

/** @param list<string> $all */
function oneTooFar(array $all): string
{
    $text = '';
    $most = count($all);
    for ($i = 0; $i <= $most; $i++) {
        $text .= $all[$i];
    }
    return $text;
}

/** @param list<string> $all */
function mayBeEmpty(array $all): string
{
    return $all[count($all) - 1];
}

/** @param list<string> $all */
function mayBeNegative(array $all, int $i): string
{
    return $i < count($all) ? $all[$i] : '';
}

/** @param list<string> $all */
function sometimesOther(array $all, bool $short): string
{
    $most = count($all);
    if ($short) {
        $most = 10;
    }
    return $most > 0 ? $all[$most - 1] : '';
}

function unquoted(string $text): string
{
    $plain = '';
    $quoted = false;
    for ($i = 0, $most = strlen($text); $i < $most; ++$i) {
        if (!$quoted && $text[$i] === ',') {
            continue;
        }
        if ($quoted && $text[$i] === '\\') {
            continue;
        }
        if ($text[$i] === '"') {
            $quoted = !$quoted;
            continue;
        }
        $plain .= $text[$i];
    }
    return $plain;
}

/**
 * @param list<string> $all
 * @param int<0, 5> $gap
 */
function withGap(array $all, int $i, int $gap): string
{
    if ($i < 0 || $i + $gap >= count($all)) {
        return '';
    }
    return $all[$i] . $all[$i + 1];
}

final class Placeholders
{
    /** @param array<string, string> $bound */
    public function add(array &$bound, string $value): string
    {
        $next = count($bound);
        $name = $this->name($next);
        if (array_key_exists($name, $bound)) {
            return '';
        }
        $bound[$name] = $value;
        return $name;
    }

    private function name(int $next): string
    {
        return ':p' . $next;
    }
}
