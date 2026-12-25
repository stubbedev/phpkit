<?php
namespace LackedMethods;
interface H { public function open(): bool; }
class S implements H { public function open(): bool { return true; } public function getId(): string { return 'a'; } public int $p = 1; public static function st(): int { return 1; } }
class N { public function none(): void {} public static function go(): \Nope\X { return new \Nope\X; } }
/** @template T */ interface P { /** @return P<T> */ public function then(): P; /** @return T */ public function wait(); }
class A {
  public H|S $h; private ?string $s = null; private ?P $promise = null; private mixed $prev = null;
  /** @var callable|null */ private $cb = null; public array $list = [];
  public function id(): string { return $this->h->getId(); }
  public function as(): void { $x = $this->h->getId(); echo $x; $this->s = $this->h->getId(); $y = $this->h->open(); }
  public function chain(): string { return $this->h->getId()->foo(); }
  public function ns(H|S|null $h): ?string { return $h?->getId(); }
  public function pr(H|S $h): int { return $h->p; }
  public function sta(H|S $h): int { return $h::st(); }
  public function un(): string { return \Nope\E::create('a'); }
  public function un2(): string { $x = \Nope\E::create('a'); return $x; }
  public function un3(): string { return N::go()->foo(); }
  public function un5(): string { return N::go()->foo; }
  public function m1(callable $f): string { return $f(); }
  public function m2(): string { $f = $this->prev; return $f(); }
  public function m3(): string { return ($this->cb)(); }
  public function m4(): string { return call_user_func($this->prev, 1); }
  public function m5(): string { return call_user_func($this->list['a'], 1); }
  public function m6(): string { return call_user_func_array($this->list['a'], [1]); }
  public function m7(mixed $f): string { if ($f) { return $f(1); } return ''; }
  public function m8(): string { return $this->list['a'](1); }
  public function m9(array $l): void { foreach ($l as $f) { $f = $f($this); } $g = array_pop($l); $g(); }
  public function m11(mixed $f): void { $x = is_callable($f) ? $f() : 1; if (is_callable($f)) { $f(); call_user_func($f); } array_map($f, [1]); usort($this->list, $f); }
}
