<?php
namespace Checks\TemplateOrder;
/**
 * @template A = int
 * @template B
 * @template C = string
 * @template-covariant D
 */
class K {}
/**
 * @template A = int
 * @template B of object
 * @param A $a
 * @param B $b
 */
function f($a, $b): void {}
/**
 * @template A = int
 * @template B
 */
interface I {}
/**
 * @template A = int
 * @template B
 */
trait T {
    /**
     * @template X = int
     * @template Y
     * @param X $x
     * @param Y $y
     */
    public function m($x, $y): void {}
}
class U { use T; }
/** @method void foo<A = int, B>(A $a, B $b) */
class M {
    /**
     * @template X = int
     * @phpstan-template Y
     * @param X $x
     * @param Y $y
     */
    public function m($x, $y): void {}
}
/**
 * @template X
 * @template Y = int
 */
class Fine {}
