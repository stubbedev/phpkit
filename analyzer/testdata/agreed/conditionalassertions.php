<?php
namespace Agreed\Conditionalassertions;
class Assert {
 /** @phpstan-assert ($x is string ? non-empty-string : int) $x */ public static function filled(string|int $x): void { if ($x === '') { throw new \Exception; } }
 /** @phpstan-assert-if-true ($strict is true ? int : int|numeric-string) $x */ public static function whole(mixed $x, bool $strict): bool { return $strict ? is_int($x) : is_numeric($x); }
 /** @template T of object
  * @param class-string<T>|null $class
  * @phpstan-assert ($class is null ? object : T) $x */ public static function object(mixed $x, ?string $class = null): void {}
}
/** @phpstan-assert ($text is string ? non-falsy-string : int) $text */ function falsy(string|int $text): void { if (!$text) { throw new \Exception; } }
function named(string $s, int $i, string|int $u): void { Assert::filled($s); \Agreed\shown($s); Assert::filled($i); \Agreed\shown($i); Assert::filled($u); \Agreed\shown($u); }
function flagged(mixed $a, mixed $b, bool $c, mixed $d): void { if (Assert::whole($a, true)) { \Agreed\shown($a); } if (Assert::whole($b, false)) { \Agreed\shown($b); } if (Assert::whole($d, $c)) { \Agreed\shown($d); } }
function objects(mixed $a, mixed $b): void { Assert::object($a); \Agreed\shown($a); Assert::object($b, \ArrayObject::class); \Agreed\shown($b); }
function used(string $text): string { falsy($text); return $text; }
