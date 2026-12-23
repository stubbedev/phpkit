<?php

namespace Docpartial;

interface I {}
class A implements I {}
final class B {}

/**
 * @template T
 * @template U of \Countable|A
 * @template V of A
 * @param int|float|null $a
 * @param int|float $b
 * @param (callable(int): bool)|null $c
 * @param T $d
 * @param U $e
 * @param V $f
 * @param mixed $g
 * @param string|null $h
 * @param A|B $i
 * @param I $j
 * @param A&\Countable $k
 * @param iterable<int> $l
 * @param array<int>|\Traversable<int> $m
 * @param array<string|int>|string $n
 * @param object $o
 * @param positive-int|numeric-string $p
 * @param class-string|string $q
 * @param bool|int $s
 */
function f(?float $a, float $b, callable $c, object $d, A $e, I $f, int $g, string $h, A $i, A $j, A $k, array $l, iterable $m, array $n, A $o, int $p, string $q, bool $s): void
{
}

/** @return int|null */
function g(): int { return 1; }

/** @return int|float */
function h(): float { return 1; }

/** @return array<int>|null */
function i(): iterable { return []; }

class C
{
    /** @var int|null */
    public int $a = 1;
    /** @var int|float */
    public float $b = 1;
    /** @var int|string */
    public const int D = 1;
    /** @param self|null $x
     * @return static|null */
    public function m(self $x): static { return $this; }
    /** @param static $x */
    public function n(self $x): void {}
}

/** @param int|null ...$x */
function v(int ...$x): void {}
