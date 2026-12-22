<?php
namespace Agreed\Existencechecks;
class R { public ?int $x = null; public O $out; static function output(): O { return new O; }
 function a(string $c): void { if (!($k = class_exists($c)) && !interface_exists($c, false) && !trait_exists($c, false)) { \Agreed\shown($c); } if (!$k || $c) { \Agreed\shown($k); } }
 function b(string $c): void { if (class_exists($c, false) || interface_exists($c, false) || trait_exists($c, false)) { \Agreed\shown($c); } }
 /** @param class-string $c */ function d(string $c): void { if (!class_exists($c)) { \Agreed\shown($c); if (interface_exists($c)) { \Agreed\shown($c); } } if (class_exists($c)) { echo 1; } elseif (enum_exists($c)) { echo 2; } }
 function e(): void { if (method_exists(static::output(), 'zz')) { static::output()->zz(); } $z = method_exists(self::output(), 'zz') ? self::output()->zz() : 1; if (method_exists(R::output(), 'yy')) { R::output()->yy(); static::output()->yy(); } if (is_int(self::$q)) {} }
 function g($d): void { if (!$d instanceof \DateTimeInterface) { return; } if (!$d instanceof \DateTimeImmutable) { \Agreed\shown($d); } }
 /** @template K of int|string
  * @template V
  * @param iterable<K, V> $a
  * @param callable(V, K, array<K, V>): bool $p */
 function h(iterable $a, callable $p): void { foreach ($a as $k => $v) { $p($v, $k, $a); } }
 static ?int $q = null;
}
class O {}
