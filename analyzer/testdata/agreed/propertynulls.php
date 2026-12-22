<?php
namespace Agreed\Propertynulls;
class Mx { protected int $w = 1; /** @var array<int, int> */ private array $ec = [];
 /** @param array<string> $l */ function longest(array $l, int $p): int { 
   
   return max($this->w, count($l) > 0 ? max(array_map(fn ($x) => strlen($x) + $p, $l)) : null); }
 function er(int $k): int { $this->ec[$k] ??= 0; ++$this->ec[$k]; \Agreed\shown([$this->ec, array_sum($this->ec)]); return array_sum($this->ec); }
 function er2(): int { \Agreed\shown([$this->ec, array_sum($this->ec)]); return array_sum($this->ec); }
}
class Vo { /** @var \stdClass|null */ protected $q;
 /** @return \stdClass|void */ function a() { return $this->q; }
 /** @return int|null */ function b() { return $this->bv(); }
 /** @return int|void */ function bv() { if (rand()) return 1; }
 /** @return void */ function c() { return null; }
 /** @return object */ function d() { return $this->dv(); }
 /** @return object|void */ function dv() { if (rand()) return $this; }
 function e() { $r = $this->bv(); \Agreed\shown($r); }
}
class Ap { function a(string $k): bool { \Agreed\shown([apcu_delete($k), apcu_exists($k), apcu_store($k, 1), apcu_add($k, 2), apcu_clear_cache()]); return apcu_delete($k); } function b(string $k): bool { return apcu_exists($k); } function c(string $k): bool { return apcu_store($k, 1, 5); } }
class Ci { /** @return string[] */ function a(string $c, ?string $p): array { $o = class_implements($c, false);  
  if ($p) { foreach (class_implements($p, false) as $i) { unset($o[$i]); } } foreach ($o as $i) { foreach (class_implements($i) as $j) { unset($o[$j]); } } return $o; } }
class Ul { public static function f(string $u): static { return match ($u) { 'a' => new Nul, 'b' => new Mxu, default => new static }; } }
class Nul extends Ul {} 
class Mxu extends Ul { public static function g(): static { \Agreed\shown([new Mxu, new static]); return new Mxu; } }
final class Fil extends Ul { public static function g(): static { return new Fil; } }
/** @return int|null */ function fpc(string $f, string $c) { \Agreed\shown(file_put_contents($f, $c)); return file_put_contents($f, $c); }
