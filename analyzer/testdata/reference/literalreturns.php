<?php
namespace LiteralReturns;
class L {
 /** @return false */ public function no(): bool { return false; }
 /** @return true */ public function yes(): bool { return true; }
 public function nat(): false { return false; }
 /** @return null */ public function nul() { return null; }
 /** @return 0 */ public function zero(): int { return 0; }
 /** @return array{a: 1} */ public function shape(): array { return ['a' => 1]; }
 /** @return false */ public static function sno(): bool { return false; }
 public function obj(): L { return $this; }
 public function never(): never { exit; }
 public function vd(): void {}
 public function go(): void {
  if ($this->no()) { echo 1; }
  if (!$this->no()) { echo 1; }
  if ($this->yes()) { echo 1; }
  if ($this->nat()) { echo 1; }
  if ($this->nul()) { echo 1; }
  if ($this->zero()) { echo 1; }
  if ($this->shape()) { echo 1; }
  if (self::sno()) { echo 1; }
  if ($this->obj()) { echo 1; }
  if ($this->vd()) { echo 1; }
  $x = $this->no() ? 1 : 2;
  $x = $this->no() ?: 2;
  while ($this->no()) { echo 1; }
  do { echo 1; } while ($this->no());
  for (; $this->no();) { echo 1; }
  if (rand() && $this->no()) { echo 1; }
  if ($this->no() || rand()) { echo 1; }
  if ($this->no() && rand()) { echo 1; }
  if (rand()) { echo 1; } elseif ($this->no()) { echo 1; }
  if ($this->no() === false) { echo 1; }
  $y = !$this->no();
  $z = $this->no() && rand();
  if (sno()) { echo 1; }
  if (nsno()) { echo 1; }
  if ($q = $this->no()) { echo 1; }
  if ($this->no() xor rand()) { echo 1; }
  match (true) { $this->no() => 1, default => 2 };
  if ($this?->no()) { echo 1; }
  if ((bool) $this->no()) { echo 1; }
  if (empty($this->no())) { echo 1; }
  $f = fn() => $this->no();
  if ($f()) { echo 1; }
  if (new L) { echo 1; }
 }
}
/** @return false */ function sno(): bool { return false; }
function nsno(): false { return false; }
interface HP { public function hasP(string $n): bool; }
/** @template T of bool */ class G { /** @return T */ public function g(): bool { throw new \Exception; }
 /** @return ($x is int ? true : false) */ public function cond($x): bool { return is_int($x); } }
trait Tr { public function t(): void { if ($this->lit()) { echo 1; } } /** @return false */ public function lit(): bool { return false; } }
class UT { use Tr; }
/** @param G<false> $g */ function g(G $g, HP $h): void {
 if ($g->g()) { echo 1; } if ($g->cond(1)) { echo 1; } if ($g->cond('a')) { echo 1; } if ($h->hasP('x')) { echo 1; }
 if (class_exists('Foo')) { echo 1; } if (extension_loaded('x')) { echo 1; } if (count([1, 2])) { echo 1; }
 if (strlen('abc')) { echo 1; }
 if (in_array(1, [1, 2], true)) { echo 1; }
 if (defined('X')) { echo 1; } if (function_exists('strlen')) { echo 1; } if (PHP_OS === 'a') { echo 1; }
 if (abs(-1)) { echo 1; }
 if (define('A', 1)) { echo 1; }
 if (settype($h, 'int')) { echo 1; }
 $s = 'x'; if (trim($s)) { echo 1; }
}
