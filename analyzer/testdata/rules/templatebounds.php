<?php

namespace Rules\Bounds;

enum Suit { case Hearts; case Spades; }

/**
 * @phpstan-type Handler callable(int): string
 * @phpstan-type Count int
 */
final class Types {
    /**
     * @template T of class-string
     * @param T $a
     */
    public function classString($a): void { echo $a; }
    /**
     * @template T of class-string<\stdClass>
     * @param T $a
     */
    public function genericClassString($a): void { echo $a; }
    /**
     * @template T of callable
     * @param T $a
     */
    public function callable($a): void { $a(); }
    /**
     * @template T of callable(int): string
     * @param T $a
     */
    public function signature($a): void { $a(1); }
    /**
     * @template T of \Closure
     * @param T $a
     */
    public function closure($a): void { $a(); }
    /**
     * @template T of \Closure(int): string
     * @param T $a
     */
    public function closureSignature($a): void { $a(1); }
    /**
     * @template T of resource
     * @param T $a
     */
    public function resource($a): void { fclose($a); }
    /**
     * @template T of true
     * @param T $a
     */
    public function true($a): void { var_dump($a); }
    /**
     * @template T of bool
     * @param T $a
     */
    public function bool($a): void { var_dump($a); }
    /**
     * @template T of null
     * @param T $a
     */
    public function null($a): void { var_dump($a); }
    /**
     * @template T of void
     * @param T $a
     */
    public function void($a): void { var_dump($a); }
    /**
     * @template T of never
     * @param T $a
     */
    public function never($a): void { var_dump($a); }
    /**
     * @template T of Suit::Hearts
     * @param T $a
     */
    public function enumCase($a): void { var_dump($a); }
    /**
     * @template T of Suit
     * @param T $a
     */
    public function enum($a): void { var_dump($a); }
    /**
     * @template T of static
     * @param T $a
     */
    public function static($a): void { var_dump($a); }
    /**
     * @template T of self
     * @param T $a
     */
    public function self($a): void { var_dump($a); }
    /**
     * @template T of Handler
     * @param T $a
     */
    public function alias($a): void { $a(1); }
    /**
     * @template T of Count
     * @param T $a
     */
    public function count($a): void { var_dump($a); }
    /**
     * @template T of scalar
     * @template U of array-key
     * @template V of list<int>
     * @template W of non-empty-string
     * @template X of int<1, 2>
     * @template Y of array{a: int}
     * @template Z of object{a: int}
     * @template A of 'x'|'y'
     * @template B of iterable<int>
     * @template C of numeric
     * @template D of callable-string
     * @template E of T
     * @template F of 'x'
     * @template G of 1.5
     * @template H of numeric-string
     * @template I of object
     * @param T $a
     * @param U $b
     * @param V $c
     * @param W $d
     * @param X $e
     * @param Y $f
     * @param Z $g
     * @param A $h
     * @param B $i
     * @param C $j
     * @param D $k
     * @param E $l
     * @param F $m
     * @param G $n
     * @param H $o
     * @param I $p
     */
    public function allowed($a, $b, $c, $d, $e, $f, $g, $h, $i, $j, $k, $l, $m, $n, $o, $p): void { var_dump($a, $b, $c, $d, $e, $f, $g, $h, $i, $j, $k, $l, $m, $n, $o, $p); }
}

/** @template T of callable */
interface Holder {}

/**
 * @template T of interface-string
 * @param T $a
 */
function named($a): void { echo $a; }

/**
 * @template T of value-of<Suit>
 * @param T $a
 */
function valueOf($a): void { var_dump($a); }

/**
 * @template T of key-of<array{a: 1, b: 2}>
 * @param T $a
 */
function keyOf($a): void { var_dump($a); }
