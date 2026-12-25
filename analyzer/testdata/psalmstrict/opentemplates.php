<?php
namespace OpenTemplates;
/** @template TValue */
class C {
  /** @template TReduceInitial
   @template TReduceReturnType
   @param  callable(TReduceInitial|TReduceReturnType, TValue): TReduceReturnType  $callback
   @param  TReduceInitial  $initial
   @return TReduceInitial|TReduceReturnType */
  public function reduce(callable $callback, $initial = null) { return $initial; }
  public function t(callable $callback, mixed $m): void {
    $this->reduce(fn ($result, $value) => is_null($result) || $value < $result ? $value : $result);
    $this->reduce(fn ($result, $value) => $result);
    $this->reduce(fn ($result, $value) => $value);
    $this->reduce(fn ($result, $value) => is_null($result) || $value < $result ? $m : $result);
    $this->reduce(fn ($result, $value) => is_null($result) ? $m : $result);
    $this->reduce(fn ($result, $value) => $result, 1);
    $this->reduce(fn ($result, $value) => is_null($result) || $value < $result ? $value : $result, $m);
    $this->reduce(function ($result, $item) use ($callback) {
            $value = $callback($item);
            return is_null($result) || $value > $result ? $value : $result;
        });
    $this->reduce(function ($result, $item) use ($callback) { return $callback($item); });
    $this->reduce(function ($result, $item) use ($callback) { return $result; });
  }
}
/** @param mixed $d */ function dd($d = null, bool $b = true): void {
    hh(fn () => $d);
    if ($d !== null) { hh(fn () => $d); }
    if ($d) { hh(fn () => $d); }
    if ($d === null) { $d = $_GET['a']; } hh(fn () => $d);
    if ($d === null) { return; } hh(fn () => $d);
}
/** @param mixed $d */ function de($d = null, bool $b = true): void {
    if ($d === null) { return; } hh(fn () => $d); }
/** @param mixed $d */ function df($d = null, bool $b = true): void {
    hh(fn () => $d ?? $_GET['a']);
    $x = $b ? $_GET['a'] : null; if ($x !== null) { hh(fn () => $x); }
    $x = $b ? $_GET['a'] : 1; if ($x !== null) { hh(fn () => $x); }
    if ($d === null) { $d = $_GET['a']; } hh(fn () => $d);
    }
function hh(callable $f): void {}
