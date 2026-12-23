<?php

declare(strict_types=1);

namespace Adversary;

final class Box
{
    public ?string $s = 'a';
    /** @var list<int> */
    public array $l = [1];

    public function clear(): void
    {
        $this->s = null;
        $this->l = [];
    }
}

function aliasedNull(Box $a, Box $b): int
{
    if ($a->s !== null) {
        $b->s = null;
        return strlen($a->s);
    }
    return 0;
}

function clearedByCallback(Box $a, \Closure $f): int
{
    if ($a->s !== null) {
        $f();
        return strlen($a->s);
    }
    return 0;
}

function referenceInArray(): int
{
    $x = 1;
    $a = [&$x];
    $b = $a;
    $b[0] = 'text';
    return $x;
}

function referencedVariable(): int
{
    $x = 1;
    $y = &$x;
    $y = 'text';
    return $x;
}

/** @param list<int> $l */
function widened(array &$l): void
{
    $l[] = 1;
}

function byReferenceForeach(): int
{
    $a = [1, 2];
    foreach ($a as &$v) {
        $v = 'text';
    }
    return $a[0];
}

function capturedByReference(): int
{
    $x = 1;
    $f = function () use (&$x): void {
        $x = 'text';
    };
    $f();
    return $x;
}

function globalChanged(): int
{
    global $g;
    $g = 1;
    changeGlobal();
    return $g;
}

function changeGlobal(): void
{
    $GLOBALS['g'] = 'text';
}

function staticKept(): int
{
    static $n = 0;
    $old = $n;
    $n = 'text';
    return $old;
}

function extracted(): int
{
    $x = 1;
    extract(['x' => 'text']);
    return $x;
}

function compacted(): int
{
    $x = 1;
    $name = 'x';
    $$name = 'text';
    return $x;
}

/** @return \Generator<int, int, string, void> */
function gen(): \Generator
{
    $sent = yield 1;
    echo strlen($sent);
}

function generatorNext(): void
{
    $g = gen();
    $g->current();
    $g->next();
}

function unserialized(): Box
{
    return unserialize('O:8:"stdClass":0:{}');
}

function keyCast(): string
{
    $a = ['12' => true];
    foreach ($a as $k => $v) {
        return $k;
    }
    return '';
}

/** @param array<string, int> $a */
function keyOf(array $a): string
{
    foreach ($a as $k => $v) {
        return $k;
    }
    return '';
}

function sorted(): string
{
    $a = ['b' => 1, 'a' => 2];
    sort($a);
    return array_key_first($a);
}

function removedInLoop(): int
{
    $a = [1, 2];
    unset($a[0]);
    return $a[0];
}

function arrayWalked(): int
{
    $a = [1];
    array_walk($a, function (&$v): void {
        $v = 'text';
    });
    return $a[0];
}

function settyped(): int
{
    $x = 1;
    settype($x, 'string');
    return $x;
}

function pregged(): string
{
    preg_match('/(a)?(b)/', 'b', $m, PREG_UNMATCHED_AS_NULL);
    return $m[1];
}

function intdivided(): int
{
    return 7 / 2;
}

function overflow(): int
{
    $x = PHP_INT_MAX;
    $x++;
    return $x;
}

function stringIncrement(): string
{
    $s = '9';
    $s++;
    return $s;
}
