<?php
namespace Agreed\Namedassertions;
class Assert {
 /** @phpstan-assert int $x */ public static function whole(bool $strict, mixed $x = 1): void { if (!is_int($x)) { throw new \Exception; } }
 /** @phpstan-assert-if-true int $x */ public static function isWhole(bool $strict, mixed $x = 1): bool { return is_int($x); }
 /** @phpstan-assert int $xs */ public static function all(mixed ...$xs): void {}
}
function named(mixed $a, mixed $b, bool $c): void { Assert::whole(x: $a, strict: $c); \Agreed\shown($a); \Agreed\shown($c); if (Assert::isWhole(x: $b, strict: true)) { \Agreed\shown($b); } }
function unpacked(array $a): void { Assert::whole(...$a); \Agreed\shown($a); Assert::whole(true, ...$a); \Agreed\shown($a); }
function variadic(mixed $a, mixed $b): void { Assert::all($a, $b); \Agreed\shown($a); \Agreed\shown($b); }
function builtin(mixed $a, int $i): void { if (is_a(allow_string: true, class: \ArrayObject::class, object_or_class: $a)) { echo 1; } if (is_int(value: $i)) { echo 1; } if (is_string(value: $a)) { \Agreed\shown($a); } }
