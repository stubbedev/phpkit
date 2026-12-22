<?php
namespace Rethrown;
use function PHPStan\dumpType;
/** @template T */ interface PI { /** @throws \Exception */ function reject(\Throwable $e): void; function wait(): void; }
/** @implements PI<mixed> */
class Pr implements PI { function reject(\Throwable $e): void {} function wait(): void {} }
class E {
  /** @var Pr|null */ private ?Pr $a = null;
  /** @var array<int, PI<mixed>>|null */ private ?array $pending = [];
  private int $n = 1;
  private function check(): bool { if ($this->n > 3) { $this->a = null; return true; } return false; }
  function thrower(): void { $this->a = null; if (rand(0,1) === 1) { throw new \Exception; } }
  function f1(): void { if ($this->a === null) { return; } try { $this->check(); } catch (\Throwable $e) { dumpType($this->a); $this->a->reject($e); } }
  function f2(): void { if ($this->a === null) { return; } try { $this->thrower(); } catch (\Throwable $e) { dumpType($this->a); } dumpType($this->a); }
  function f3(): void { if ($this->a === null) { return; } try { $this->check(); echo 1; } catch (\Throwable $e) { dumpType($this->a); } dumpType($this->a); }
  function f4(): void { if ($this->a === null) { return; } try { $this->check(); $this->thrower(); } catch (\Throwable $e) { dumpType($this->a); } dumpType($this->a); }
  function f5(): \Closure { return function (): void { if ($this->a === null) { return; } try { $this->check(); } catch (\Throwable $e) { dumpType($this->a); } }; }
  function f6(): void { if ($this->a === null) { return; } try { $this->check(); } finally { dumpType($this->a); } }
  function f7(): void { while ($p = current($this->pending)) { dumpType($p); next($this->pending); dumpType($p); $p->wait(); } }
  function f8(): void { reset($this->pending); dumpType($this->pending); while ($p = current($this->pending)) { dumpType($p); dumpType($this->pending); next($this->pending); dumpType($this->pending); $p->wait(); if ($this->check()) { return; } } }
  function f9(): void { while (true) { reset($this->pending); dumpType($this->pending); while ($p = current($this->pending)) { next($this->pending); $p->wait(); } if ($this->check()) { return; } } }
}
/** @param list<string>|null $a
 *  @param list<int>|int $b */
function edges($a, $b, ?int $c): void {
  dumpType(reset($a)); dumpType(end($a)); dumpType(key($a)); dumpType(next($a)); dumpType(array_key_first($a)); dumpType(current($b)); dumpType(array_pop($a)); dumpType(array_shift($a));
  dumpType(key($c));
}
class SM { public ?int $x = 1; static ?int $s = 1; function clear(): void { $this->x = null; }
 private static function sclear(): void { if (rand(0,1) === 1) { throw new \Exception; } self::$s = null; }
 function f(): void { if ($this->x === null || self::$s === null) { return; } try { self::sclear(); } catch (\Exception $e) { dumpType(self::$s); } dumpType(self::$s); }
 function g(SM $o): void { if ($o->x === null) { return; } try { $o->clear(); } catch (\Exception $e) { dumpType($o->x); } dumpType($o->x); }
 function h(SM $o): void { if ($o->x === null) { return; } try { $o->clear(); $o->clear(); } catch (\Exception $e) { dumpType($o->x); } dumpType($o->x); }
 function i(SM $o): void { if ($o->x === null) { return; } try { preg_match('/a/', 'a', $m); preg_match('/a/', 'a', $n); $o->clear(); } catch (\Exception $e) { dumpType($m); dumpType($n); } }
}
