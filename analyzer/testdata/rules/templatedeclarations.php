<?php

namespace Rules\TemplateDeclarations;

trait Tr {}
final class UsesTrait { use Tr; }
interface Plain {}

/**
 * @template T
 */
interface Box {}

/** @template-covariant T */
interface Out {}

/** @template-contravariant T */
interface In {}

/**
 * @template A of B
 * @template B of A
 */
class Circular {}

/**
 * @template A of A
 */
class SelfCircular {}

/**
 * @template A = B
 * @template B = A
 */
class CircularDefault {}

/** @template Plain */
class SameName {}

/** @template T of Tr */
class TraitBound {}

/** @template T = Tr */
class TraitDefault {}

/** @template T of int = string */
class BadDefault {}

/** @template T of Box<int> = Box<string> */
class BadDefault2 {}

/** @template T of Plain = \stdClass */
class BadDefault3 {}

/** @implements Box<Tr> */
class ArgTrait implements Box {}

/** @implements Box<int> */
class BoxInt implements Box {}

/**
 * @extends BoxInt
 * @implements Box<string>
 */
class Conflict extends BoxInt implements Box {}

/** @extends Box<int> */
interface IBoxInt extends Box {}
/** @extends Box<string> */
interface IBoxString extends Box {}
interface IConflict extends IBoxInt, IBoxString {}

final class CConflict implements IBoxInt, IBoxString {}

/** @implements Box<covariant int> */
class CallSite implements Box {}

/** @implements Box<*> */
class CallSiteStar implements Box {}

final class Uses
{
    /** @var Out<covariant int> */
    public $a;
    /** @var Out<contravariant int> */
    public $b;
    /** @var In<contravariant int> */
    public $c;
    /** @var In<covariant int> */
    public $d;
    /** @var Box<covariant int> */
    public $e;
    /** @var Out<*> */
    public $f;

    /**
     * @param Out<covariant int> $a
     * @return Out<contravariant int>
     */
    public function m($a, Tr $x) { throw new \Exception(); }

    /**
     * @template Plain
     * @template X of Y
     * @template Y of X
     * @template Z of Tr
     * @template Q of int = string
     * @param Plain $p
     * @param X $x
     * @param Y $y
     * @param Z $z
     * @param Q $q
     */
    public function t($p, $x, $y, $z, $q): void {}

    /**
     * @template-covariant V
     * @param V $v
     * @return V
     */
    public function v($v) { return $v; }
}

/**
 * @template Plain
 * @template X of Y
 * @template Y of X
 * @template Z of Tr
 * @template Q of int = string
 * @template-covariant C
 * @param Plain $p
 * @param X $x
 * @param Y $y
 * @param Z $z
 * @param Q $q
 * @param C $c
 * @param Out<covariant int> $o
 * @return In<covariant int>
 */
function f($p, $x, $y, $z, $q, $c, $o) { throw new \Exception("$p$x$y$z$q$c$o"); }
