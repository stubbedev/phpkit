<?php

namespace Text;

const ROOT = __DIR__;
const SUFFIX = 'Controller';

final class Parts
{
    private const BASE = 'App\\';

    private string $prefix = 'x';

    public function __construct(private string $name) {}

    public function className(string $kind): string
    {
        $class = self::BASE . ucfirst($kind) . SUFFIX;

        return $class;
    }

    public function property(): string { return "get$this->name" . 'Attribute'; }

    public function braces(string $n): string { return "a\t{$n}b${n}"; }
}

function directory(): string { return __DIR__ . '/views/' . 'a.php'; }

function above(): string { return dirname(__DIR__) . '/b.php'; }

function twice(): string { return \dirname(__FILE__, 3); }

function file(): string { return __FILE__ . '.bak'; }

function variables(string $name): string
{
    $dir = __DIR__ . '/lang';
    $path = "$dir/$name.php";

    return $path;
}

function appended(int $n): string
{
    $s = 'a';
    $s .= $n;
    $s .= 'b' . 4 . true . null;

    return $s;
}

function several(bool $b, string $x): string
{
    $s = $b ? 'one' : 'two';
    $s = $x . $s;

    return 'is ' . $s;
}

function branches(bool $b, string $x): string
{
    if ($b) {
        $s = $x . '1';
    } else {
        $s = $x . '2';
    }

    return 'is ' . $s;
}

function loops(int $n, string $x): string
{
    $s = '';
    while ($n--) {
        $s .= $x . ',';
    }

    return $s . '.';
}

function cast(int $n): string { return (string) $n . '!'; }

function numbers(int $n): int { return $n + 1; }

function item(string $x): string
{
    $list = [];
    $list['a'] = 'x' . $x;

    return $list['a'];
}

function heredoc(string $x): string
{
    return <<<TEXT
        a $x
        TEXT;
}

function root(): string { return ROOT . '/c.php'; }

function never(string $x): string
{
    return 'a' . $x;

    return 'b' . $x;
}
