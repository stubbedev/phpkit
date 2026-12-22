<?php
namespace Agreed\Templatearguments;
class Arr {
  /** @template TValue
   * @template TArray of array
   * @param TArray|TValue|null $value
   * @return ($value is null ? array{} : ($value is array ? TArray : array{TValue})) */
  public static function wrap($value) { return is_array($value) ? $value : [$value]; }
  /** @template TValue
   * @template TArray of array
   * @param TArray|TValue|null $value
   * @return ($value is null ? array{} : ($value is array ? TArray : array{TValue})) */
  public static function wrap2($value) { if ($value === null) { return []; } if (is_array($value)) {  return $value; }  return [$value]; }
  /** @template TValue
   * @template TArray of array
   * @param TArray|TValue|null $value
   * @return array{}|TArray|array{TValue} */
  public static function wrap3($value) { if ($value === null) { return []; } if (is_array($value)) { return $value; } return [$value]; }
  /** @template TValue
   * @template TArray of array
   * @param TArray|TValue $value
   * @return TArray */
  public static function wrap4($value) { if (is_array($value)) { return $value; } return []; }
  /** @template T
   * @param T $value
   * @return ($value is null ? array{} : array{T}) */
  public static function w5($value) { return [$value]; }
  /** @template T
   * @param T $value
   * @return ($value is int ? string : T) */
  public static function w6($value) { return [$value]; }
  /** @template T
   * @param T $value
   * @return ($value is int ? string : int) */
  public static function w7($value) { return rand() ? 1.5 : 5; }
}
/** @template T of array
 * @param T|int $x
 * @return T */
function f($x) { return []; }
/** @template T of object
 * @template U
 * @param T|U $x
 * @return array<T|U> */
function g($x) { return []; }
/** @template T of \Traversable
 * @param T $x
 * @return T */
function h($x) { return $x; }
/** @template T of array
 * @param T $x
 * @return T */
function k($x) { return $x; }
/** @template T of array
 * @param T|null $x
 * @return T */
function kk($x) { return $x; }
/** @param mixed $m */
function t($m, $i, string $s, ?int $n, object $o, ?object $oo, int $int, array $a): void {
  Arr::wrap($m); Arr::wrap($i); 
  Arr::wrap($s);
  Arr::wrap($n);
  Arr::wrap(null);
  Arr::wrap2($a);
  $_ = f($m);
  $_ = f($i);
  $_ = f($int);
  $_ = g($m);
  $_ = g($s);
  $_ = g($oo);
  $_ = h($m);
  $_ = h($o);
  $_ = k($m);
  $_ = k($i);
  $_ = kk($m);
  $_ = kk(null);
}
