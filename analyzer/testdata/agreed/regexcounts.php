<?php
namespace Agreed\Regexcounts;
function m(string $s, string $t): void {
  $r = match (true) {
    str_ends_with($s, 'x') => 1,
    (bool) preg_match('/(a+)=(b+)/', $s, $m) => \Agreed\shown($m),
    preg_match('/(c+)/', $s, $n) === 1 => \Agreed\shown($n),
    default => 0,
  };
  $e = preg_match('/^(\d+)$/', $s, $ma);
  $f = preg_match('/^(\d+)$/', $t, $mb);
  if ($e && $f) { \Agreed\shown([$ma, $mb]); echo $ma[1], $mb[1]; }
  if (preg_match('/(\d+)/', $s, $mc) > 0) { \Agreed\shown($mc); }
  if (!preg_match('/(\d+)/', $s, $md)) { return; }
  \Agreed\shown($md);
  $g = (bool) preg_match('/(\d+)/', $s, $me);
  if ($g) { \Agreed\shown($me); }
  $h = preg_match('/(\d+)/', $s, $mf);
  if ($h > 0) { \Agreed\shown($mf); }
  if (false === preg_match('/(\d+)/', $s, $mg)) { throw new \Exception; }
  \Agreed\shown($mg);
  if ($h === 0) { return; }
  \Agreed\shown($mf);
}
class A { public int $x = 1; protected int $y; private int $z; public static function f(A $a, F $f): void { unset($a->x, $a->y, $a->z); unset($f->x); }
 function g(): void { unset($this->x);
 $c = clone $this; unset($c->x);
 $n = new self; unset($n->x);
 $m = new static; unset($m->x); }
 static function mk(): static { return new static; }
 static function h(): void { $i = static::mk(); unset($i->x); } }
final class F { public int $x = 1; }
function u(A $a, F $f): void { unset($a->x);
 unset($f->x);
 $n = new A; unset($n->x);
 $c = clone $a; unset($c->x); }
function d(): void { $d = new \DOMDocument; $e = $d->appendChild($d->createElement('a'));  $e->setAttribute('a','b');
  }
class R extends \Redis { public function geo($k, $o = []): mixed { return 1; }
 public function sort($key, $options = null): \Redis|array|bool|int { return 1; } }
class P { 
 /** @param array<mixed> $a */
 public function __construct(public readonly array $a, 
   /** @var string[] */ public array $b, 
   /** @var string[]|null */ public ?array $c = null,
   public array $d = [], private array $e = []) {} }
