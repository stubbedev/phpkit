<?php
namespace Sentclosures;
use function PHPStan\dumpType;
class C {
  /** @var (\Closure('out'|'err', string): bool)|null */ private ?\Closure $cb = null;
  /** @var (\Closure('p'|'q', string): bool)|null */ private static ?\Closure $sb = null;
  /** @param \Closure('x'|'y'): bool $c */ private function take(\Closure $c): void {}
  function a(): void { $w = static function (string $type, string $data): bool { dumpType($type); return $type === 'out'; }; $this->cb = $w; }
  function c(): void { $this->cb = $w = static function (string $type, string $data): bool { dumpType($type); return $type === 'out'; }; if ($this->cb === $w) { $this->cb = null; } }
  function d(): void { $w = static function (string $type): bool { dumpType($type); return $type === 'x'; }; $this->take($w); }
  function e(): void { $this->take($w = static function (string $type): bool { dumpType($type); return $type === 'x'; }); }
  function e2(): void { $this->take($w = static function (string $type): bool { dumpType($type); return $type === 'x'; }); $w('z'); }
  function h(): void { $w = static function (string $type): void { dumpType($type); }; $w('a'); $w('b'); }
  function i(): void { $w = static function ($type): void { dumpType($type); }; $this->cb = $w; }
  function j(): void { $w = static function (string $type): bool { dumpType($type); return true; }; self::$sb = $w; }
  function k(): void { $w = static function (string $type): bool { dumpType($type); return true; }; if ($w !== null) { $w('l'); } if ($w) { $w('k'); } }
  function l(): void { $w = static function (string $type): bool { dumpType($type); return true; }; if ($w instanceof \Closure) { $w('l'); } if (is_callable($w)) { $w('k'); }}
  function m(): void { $w = $v = static function (string $type): bool { dumpType($type); return true; }; $w('l'); $v('k'); }
  function n(): void { $w = static function (int|string $type): bool { dumpType($type); return true; }; $w(1); echo isset($w); echo empty($w); echo $w ? 1 : 2; $a = $w; }
  function o(): void { $w = static function (string $type): bool { dumpType($type); return true; }; $w('l'); $a = [$w]; }
  function p(): void { $w = static function (string $type): bool { dumpType($type); return true; }; $w('l'); $a = clone $w; }
  function q(array $x): void { $w = fn (int $type): int => $type * 2; dumpType($w(3)); $w(4); }
  function r(mixed $x): void { $w = static function (string $type): bool { dumpType($type); return true; }; $w($x); }
  function s(?string $x): void { $w = static function (string $type): bool { dumpType($type); return true; }; $w($x); }
  function t(): void { $w = static function (string $type = 'd'): bool { dumpType($type); return true; }; $w('a'); $w(); }
}
