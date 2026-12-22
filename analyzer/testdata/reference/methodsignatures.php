<?php
namespace Methodsignatures;
/** @template T */
interface Box {
  /** @return T */
  public function get();
  /** @param T $x */
  public function put($x): void;
  /** @return static */
  public function me();
  /** @return $this */
  public function self();
  public function untyped($x);
  /** @return mixed */
  public function mix();
  /** @return void */
  public function nothing();
  /** @param int $i
   * @param string|null $s */
  public function ints($i, $s);
  /** @return array<string, int>|null */
  public function arr();
  /** @param callable(int): string $c */
  public function call($c);
  /** @return string */
  public static function st();
  /** @param int $i */
  public function __construct($i);
  /** @return iterable<int> */
  public function it();
  /** @param array<mixed> $a */
  public function am($a);
  /** @return \Iterator<int, string> */
  public function iter();
}
/** @implements Box<string> */
abstract class A implements Box {
  /** @return string|int */
  public function get() { return 1; }
  /** @param non-empty-string $x */
  public function put($x): void {}
  /** @return static */
  public function me() { return $this; }
  /** @return static */
  public function self() { return $this; }
  /** @param int $x */
  public function untyped($x) {}
  /** @return int */
  public function mix() { return 1; }
  /** @return int */
  public function nothing() { return 1; }
  /** @param int<1, max> $i
   * @param string $s */
  public function ints($i, $s) {}
  /** @return array<string, int|string>|null */
  public function arr() { return null; }
  /** @param callable(int): int $c */
  public function call($c) {}
  /** @return string|int */
  public static function st() { return 1; }
  /** @param int<0, 1> $i */
  public function __construct($i) {}
  /** @return array<int|string> */
  public function it() { return []; }
  /** @param array<string, mixed> $a */
  public function am($a) {}
  /** @return \Generator<int, string> */
  public function iter() { yield ''; }
}
/** @template U
 * @implements Box<U> */
final class F implements Box {
  /** @return U */
  public function get() { throw new \Exception; }
  /** @param U $x */
  public function put($x): void {}
  /** @return F<U> */
  public function me() { return $this; }
  public function self() { return $this; }
  public function untyped($x): void {}
  /** @return mixed */
  public function mix() { return 1; }
  public function nothing() { return; }
  /** @param int|null $i
   * @param mixed $s */
  public function ints($i, $s) {}
  /** @return array<string, int> */
  public function arr() { return []; }
  /** @param callable(int|string): string $c */
  public function call($c) {}
  /** @return mixed */
  public static function st() { return ''; }
  public function __construct($i) {}
  /** @return \Traversable<int, int> */
  public function it() { return new \ArrayIterator([]); }
  /** @param array<array-key, mixed> $a */
  public function am($a) {}
  /** @return \Iterator<mixed, string> */
  public function iter() { yield ''; }
}
