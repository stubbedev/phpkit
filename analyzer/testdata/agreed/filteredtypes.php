<?php
namespace Agreed\Filteredtypes;
class Atomic { public function id(): string { return ''; } } class TCallable extends Atomic { /** @var ?list<int> */ public ?array $params = null; public function with(): static { return $this; } } class TClosure extends Atomic { public function with(): static { return $this; } }
/** @psalm-immutable
 * @api */
trait HasInter { public array $extra = []; }
/** @psalm-immutable */
trait HasInter2 { public array $extra = []; }
/** @immutable */
trait HasInter3 { public array $extra = []; }
/** @psalm-immutable
 * @api */
class Named { use HasInter; public bool $x = false; public ?string $s = null; }
class Named2 { use HasInter; }
/** @phpstan-immutable */ class Named3 { use HasInter; }
/** @immutable */ class Named4 { public int $a = 1; use HasInter2; }
/** @phpstan-readonly */ class Named5 { public int $a = 1; }
class Named6 { use HasInter3; /** @readonly */ public int $a = 1; }
/** @psalm-readonly */
class C {
  /** @var array<string, Atomic> */
  public array $types = [];
  /** @var array<string, Atomic> */
  private static array $st = [];
  /** @return array<string, TCallable> */
  function g1(): array { return array_filter($this->types, static fn($type): bool => $type instanceof TCallable); }
  /** @return array<string, TCallable> */
  function g1b(): array { return array_filter($this->types, static fn(Atomic $type): bool => $type instanceof TCallable); }
  /** @return array<string, TCallable> */
  function g1c(): array { return array_filter($this->types, static function ($type): bool { return $type instanceof TCallable; }); }
  /** @return non-empty-list<Atomic> */
  function g3(): array { $r = []; foreach ($this->types as $t) { $r = [...$r, ...match (true) { $t instanceof TCallable => $this->g3(), default => [$t] }]; } \Agreed\shown($r); return $r; }
  /** @return non-empty-list<string> */
  function g3b(): array { $p = [(string) php_ini_loaded_file()]; $s = php_ini_scanned_files(); if ($s !== false) { $p = array_merge($p, array_map('trim', explode(',', $s))); } \Agreed\shown($p); return $p; }
  /** @param list<string> $a
   * @param list<int> $b
   * @param array<int, string> $c
   * @param array<string, string> $d
   * @return list<string> */
  function g4(array $a, array $b, array $c, array $d): array { \Agreed\shown([...$a, 'x']); \Agreed\shown([...$a, ...$b]);
   \Agreed\shown([...$c]);
   \Agreed\shown([...$d, ...$a]);
   \Agreed\shown(['x', ...$a, 'y']);
   \Agreed\shown(['x', ...$a]);
   foreach ($a as $q) { $a = [...$a, $q]; } \Agreed\shown($a);
   $z = []; foreach ($b as $q) { $z = [...$z, $q, ...$b]; } \Agreed\shown($z);
   foreach ($b as $i => $q) { $b[$i] = 5; } \Agreed\shown($b);
   for ($i = 0; $i < count($a); $i++) { $a[$i] = 'q'; } \Agreed\shown($a);
   return [...$a, self::class];
  }
  /** @template T of TCallable|TClosure
   * @param T $c
   * @return array{T, list<int>} */

  /** @template T of TCallable|TClosure
   * @param T $c
   * @return array{T, list<int>} */
  static function rename(TCallable|TClosure $c): array { return [$c, []]; }
}
/** @psalm-type SR = array{self: int, st: list<SR>}
 * @psalm-type FR = array{self: int, q: string}
 * @psalm-type PR = array{a: int, b: int, workers: list<int>} */
class R {
  /** @var array<string, SR> */
  static array $s = [];
  /** @var array<string, FR> */
  static array $f = [];
  /** @var ?PR */
  static ?array $pool = null;
  /** @template T of SR|FR
   * @param array<string, T> $r
   * @return list<T> */
  private static function ranked(array $r): array { return array_values($r); }
  static function x(int $v, string $step): void { \Agreed\shown(self::$s); $x = self::ranked(self::$s); \Agreed\shown($x); $y = self::ranked(self::$f); \Agreed\shown($y); 
    if (self::$pool === null) { return; }
    self::$pool['a'] = $v; 
    self::$pool['b'] += 5; 
    self::$pool['workers'][] = 5; 
    \Agreed\shown(self::$pool); 
    self::$pool[$step] = 5; 
  }
  static function y(int $v, string $step): void { self::$pool['a'] = 5;
    \Agreed\shown(self::$pool); }
  static function z(string $k, int $v): void { $r = self::$s[$k] ?? ['self' => 1, 'st' => []]; $r['self'] += 5; self::$s[$k] = $r; self::$f[$k]['self'] = 5;  }
  /** @template TE of object
   * @template TR
   * @param callable(TE): TR $h
   * @param TE $e
   * @return TR */
  static function timed(callable $h, object $e, string $c): mixed { return $h($e); }
  /** @param class-string<HI> $h
   * @param class-string $k
   * @param HI $o */
  static function t(string $h, string $k, HI $o): void {
   self::timed([$k, 'af'], new R, 's');
   self::timed([$o, 'af'], new R, 's');
   self::timed([$o, 'nope'], new R, 's');
   self::timed([HI::class, 'af'], new R, 's');
   self::timed('strlen', new R, 's');
  }
}
interface HI { static function af(R $e): void; }
