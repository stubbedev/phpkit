<?php
namespace Constructedstatics;
use function PHPStan\dumpType;
/**
 * @template T
 */
class Box {
  /**
   * @param T $v
   */
  final function __construct(protected $v) {}
  /** @return static */
  function a() { dumpType(new static($this->v)); return new static($this->v); }
  /** @return static */
  function b() { dumpType(new static(1)); return new static(1); }
  /** @return static<T> */
  function c() { return new static($this->v); }
  /** @return static<int> */
  function d() { return new static(1); }
  /** @return static<int> */
  function e() { return new static('a'); }
  /** @return static */
  function f() { dumpType($this); return $this; }
  /** @return $this */
  function g() { return new static($this->v); }
  /** @return static */
  function h() { return new self($this->v); }
  /** @return self<T> */
  function i() { return new static($this->v); }
  function j(): static { return new static($this->v); }
  function k(): static { return new static('x'); }
  function l(): static { return $this; }
  function m() { $f = function (): static { return $this; }; dumpType($f); dumpType($f()); return $f(); }
  function n() { $f = fn (): static => new static($this->v); dumpType($f); dumpType($f()); return $f(); }
  function o() { $f = function (): static { return new static(1); }; dumpType($f()); return $f; }
  /** @return static<T> */
  function p() { return $this; }
  /** @return static<T> */
  function q() { $f = function (): static { return $this; }; return $f(); }
  /** @return self<int> */
  function r() { $f = function (): static { return $this; }; return $f(); }
  /** @return static<string> */
  function s() { return $this; }
  function t(): self { return new static(1); }
  /** @param static $x */
  function u($x): void { dumpType($x); }
  function v(): void { $this->u($this); $this->u(new static($this->v)); $this->u(new static(1)); $this->u(new self($this->v)); }
  /** @var static|null */
  private $w;
  function x(): void { dumpType($this->w); $this->w = $this; $this->w = new static($this->v); $this->w = new static(1); }
}
/** @template T */
class NoCtor {
  /** @return static */
  function a() { dumpType(new static); return new static; }
  /** @return static<T> */
  function b() { return new static; }
}
/** @template T @template-covariant U */
final class Fin {
  /** @param T $t @param U $u */
  function __construct(private $t, private $u) {}
  /** @return static */
  function a() { return new static($this->t, $this->u); }
  /** @return static */
  function b() { return new static(1, 2); }
  function c(): static { return new self($this->t, $this->u); }
}
/** @param Box<int> $b */
function use_($b): void { dumpType($b->a()); dumpType($b->j()); dumpType($b->m()); dumpType($b->n()); dumpType($b->f()); dumpType($b->c()); dumpType($b->d()); }
/** @template T */
class More {
  /** @param T $v */
  final function __construct(protected $v) {}
  /** @param mixed $m */
  function a($m) { $f = function () use ($m): static { return $m; }; dumpType($f()); return $f; }
  /** @return static */
  function b() { $f = function (): static { return $this; }; return $f(); }
  /** @return static */
  function c() { return (fn (): static => new static(2))(); }
  /** @return array<static> */
  function d() { return [new static($this->v), $this]; }
  /** @return array<static> */
  function e() { return [new static(3)]; }
  /** @return static|null */
  function f() { return new static(3); }
  /** @return \Generator<int, static> */
  function g() { yield new static($this->v); yield $this; yield new static(5); }
  /** @return static */
  function h() { return $this->b(); }
  /** @return static */
  function i() { return $this->k(); }
  /** @return static<int> */
  function k() { return new static(1); }
  /** @return static */
  function l() { return clone $this; }
  /** @return static */
  static function m() { return new static(1); }
}
/** @template U @extends More<U> */
class Kid extends More {
  /** @return static */
  function b() { return parent::b(); }
  /** @return static */
  function c() { return $this->a(1)(); }
  /** @return static */
  function l() { return new static($this->v); }
}
/** @extends More<int> */
class Leaf extends More {
  /** @return static */
  function b() { return new static(1); }
  /** @return static */
  function c() { return new static('a'); }
  /** @return static */
  function l() { return $this->k(); }
}
/**
 * @template T
 * @template-covariant U
 */
final class Fin2 {
  /**
   * @param T $t
   * @param U $u
   */
  function __construct(private $t, private $u) {}
  /** @return static */
  function a() { dumpType(new static($this->t, $this->u)); return new static($this->t, $this->u); }
  /** @return static */
  function b() { return new static(1, 2); }
  function c(): static { return new self($this->t, $this->u); }
  function d(): static { return new self(1, $this->u); }
  function e(): self { return new self(1, $this->u); }
  /** @return static */
  function f() { return $this; }
}
/** @template T */
abstract class Abs {
  /** @param T $v */
  final function __construct(protected $v) {}
  /** @return static */
  function a() { return new static(1); }
  /** @return static */
  function b() { return new static($this->v); }
}
