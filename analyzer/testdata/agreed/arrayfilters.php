<?php
namespace Agreed\Arrayfilters;
interface A {} class B implements A { public ?int $n = null; } class C2 implements A {}
class X { 
 /** @param array<string, A> $a
  * @param list<int|string|null> $l
  * @param array{a: int, b?: string|null, c: null} $s
  * @param array<string, ?B> $q
  * @param array<string, string|int> $kk
  * @param array<string|int, string|int> $ki */
 function f(array $a, array $l, array $s, array $q, array $kk, array $ki, callable $cb): void {
  \Agreed\shown(array_filter($a, fn($t) => $t instanceof B));
  \Agreed\shown(array_filter($a, static function (A $t): bool { return $t instanceof B; }));
  \Agreed\shown(array_filter($a, static function (A $t): bool { $x = 1; return $t instanceof B; }));
  \Agreed\shown(array_filter($l, 'is_string'));
  \Agreed\shown(array_filter($l, is_string(...)));
  \Agreed\shown(array_filter($l, fn($x) => $x !== null));
  \Agreed\shown(array_filter($l, fn($x) => is_int($x) && $x > 5));
  \Agreed\shown(array_filter($s, fn($x) => $x !== null));
  \Agreed\shown(array_filter($s, 'is_int'));
  \Agreed\shown(array_filter($ki, 'is_string', ARRAY_FILTER_USE_KEY));
  \Agreed\shown(array_filter($ki, fn($k) => is_int($k), ARRAY_FILTER_USE_KEY));
  \Agreed\shown(array_filter($ki, fn($v, $k) => is_int($k) && is_string($v), ARRAY_FILTER_USE_BOTH));
  \Agreed\shown(array_filter($q, fn($b) => $b?->n !== null));
  \Agreed\shown(array_filter($l, $cb));
  \Agreed\shown(array_filter($l, fn($b) => true));
  \Agreed\shown(array_filter($l, fn($b) => false));
  \Agreed\shown(array_filter($l, fn() => rand() > 5));
  \Agreed\shown(array_filter($l));
  \Agreed\shown(array_filter($l, null));
  \Agreed\shown(array_filter($l, null, ARRAY_FILTER_USE_KEY));
  \Agreed\shown(array_filter($l, 'strlen'));
  \Agreed\shown(array_values(array_filter($a, fn($t) => $t instanceof B || $t instanceof C2)));
  \Agreed\shown(array_filter($l, self::isS(...)));
  \Agreed\shown(array_filter($l, [self::class, 'isS']));
  \Agreed\shown(array_filter($l, [$this, 'isT']));
  \Agreed\shown(array_filter($l, $this->isT(...)));
 }
 /** @phpstan-assert-if-true string $x */
 static function isS(mixed $x): bool { return is_string($x); }
 /** @phpstan-assert-if-true string $x */
 function isT(mixed $x): bool { return is_string($x); }
}
