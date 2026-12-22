<?php

namespace Rules\References;

function assigned(int &$i, ?string &$s, array &$a, string &...$rest): void
{
    $i = 'a';
    $i = 1;
    $i += 1.5;
    $s = 1;
    $s = null;
    $s .= 'x';
    $a[] = 1;
    $a = 1;
    $rest = [1];
    $rest[] = 2;
}

function more(int &$i, int &$j, ?int &$n, bool &$b, string &$text): void
{
    $i++;
    $j = null;
    $n = null;
    foreach (['a'] as $i) {
        echo $i;
    }
    [$j, $k] = ['a', 'b'];
    unset($b);
    $b = 1;
    preg_match('/a/', 'b', $text);
    $text = $k;
}

/** @param list<int> $l */
function lists(array &$l, int &$i): void
{
    $l[] = 'a';
    $l['x'] = 1;
    sort($l);
    $l = ['a' => 1];
    $f = function () use (&$i): void {
        $i = 'x';
    };
    $f();
    $c = static fn () => $i = 'x';
    $c();
}

/**
 * @param-out int $i
 * @param-out string $s
 * @param-out list<int> $l
 */
function out(mixed &$i, ?string &$s, array &$l, bool $b): void
{
    $i = 'a';
    $s = null;
    if ($b) {
        return;
    }
    $s = 'x';
    $i = 1;
}

/** @param-out int $i */
function never(string &$i): void
{
}

/** @param-out int $i */
function set(string &$i): void
{
    $i = 1;
}

/** @param-out int $i */
function threw(string &$i): void
{
    throw new \Exception($i);
}

/**
 * @template T
 * @param T $value
 * @param-out T $out
 */
function generic($value, mixed &$out): void
{
    $out = $value;
    $out = 1;
}

class Box
{
    /** @param-out int $i */
    public function m(?int &$i): int
    {
        $i = 'a';

        return 1;
    }

    /** @param-out positive-int $i */
    public static function s(int &$i): int
    {
        $i = 0;
        $i = 5;

        return 1;
    }

    /** @param int $u */
    public function doc(&$u, int|string &$v): void
    {
        $u = 'x';
        $v = [];
        $v = anything();
    }
}

/** @return mixed */
function anything()
{
    return 1;
}

interface Contract
{
    /** @param-out int $i */
    public function m(mixed &$i): void;
}

final class Impl implements Contract
{
    public function m(mixed &$i): void
    {
        $i = 'x';
    }
}

function gen(int &$i): \Generator
{
    $i = 'x';
    yield 1;
}

function wide(int|string &$v, ?int &$n, bool &$b, int|string &$u, bool &$c): void
{
    $v = 1;
    $n = 1;
    $b = true;
    $c = rand(0, 1) === 1;
}

/**
 * @param-out int|string $v
 * @param-out ?int $n
 * @param-out bool $b
 */
function wideOut(mixed &$v, mixed &$n, mixed &$b): bool
{
    $v = 1;
    $n = 1;
    $b = true;
    if (rand(0, 1) === 1) {
        return true;
    }
    $n = null;
    if (rand(0, 1) === 1) {
        throw new \Exception();
    }

    return true;
}

final class Wide
{
    private ?int $never = 1;
    private bool $flag = false;
    private bool $both = false;
    private int|string $union = 1;
    /** @var int|string */
    private $doc = 1;
    /** @var int|string|null */
    private $undefaulted;
    private static ?int $static = 1;
    protected ?int $visible = 1;
    private ?self $assigned = null;
    private int|string|null $three = null;

    public function __construct(private ?int $promoted = 1)
    {
        $this->both = true;
        $this->undefaulted = 'a';
        $this->assigned = new self();
        $this->three = 'x';
    }

    public function read(): string
    {
        return $this->never . $this->flag . $this->both . $this->union . $this->doc . $this->undefaulted . self::$static . $this->visible . $this->assigned?->read() . $this->three . $this->promoted;
    }

    private function flagged(): bool
    {
        return true;
    }

    private function flag(int $i): bool
    {
        if ($i === 1) {
            return true;
        }

        return true;
    }

    /** @return bool|int */
    private function mixed(int $i)
    {
        return $i;
    }

    public function open(int $i): bool
    {
        return $i === 1 ? false : false;
    }

    public function refs(?int &$x): void
    {
        $this->flagged();
        $this->flag(1);
        $this->mixed(1);
        $x = 1;
    }
}

class Open
{
    public function refs(?int &$x): void
    {
        $x = 1;
    }

    private function hidden(?int &$x): void
    {
        $x = 1;
    }

    public function call(): void
    {
        $y = null;
        $this->hidden($y);
        echo $this->flag();
    }

    public function flag(): bool
    {
        echo 1;

        return true;
    }
}

function flag(int $i): bool
{
    echo $i;
    if ($i === 1) {
        return true;
    }

    return true;
}

$closure = function (int $i): bool {
    if ($i === 1) {
        return true;
    }

    return true;
};
$arrow = fn (int $i): bool => true;
$union = fn (int $i): int|string => 1;
$long = function (int $i): int|string { return $i; };
