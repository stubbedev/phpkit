<?php
namespace Agreed\Statementasserts;
class A {
 /** @psalm-assert !false $value */ static function nf(mixed $value): void { }
 /** @psalm-assert !empty $value */ static function ne(mixed $value): mixed { return $value; }
 /** @psalm-assert string $value */ static function st(mixed $value): mixed { return $value; }
 /** @psalm-assert string $value
  * @psalm-assert !empty $value */ static function sne(mixed $value): mixed { return $value; }
 /** @phpstan-assert !null $value */ static function nn(mixed $value): mixed { return $value; }
 static function a(string|false|null $v): void { null === $v || static::nf($v); \Agreed\shown($v); }
 static function b(string|false|null $v): void { null === $v || static::ne($v); \Agreed\shown($v); }
 static function c(string|false|null $v): void { null === $v || static::st($v); \Agreed\shown($v); }
 static function d(string|false|null $v): void { null === $v || static::sne($v); \Agreed\shown($v); }
 static function e(string|false|null $v): void { null === $v || self::nn($v); \Agreed\shown($v); }
 static function f(string|false|null $v): void { false === $v || self::nn($v); \Agreed\shown($v); }
 static function g(string|false|null $v): void { null !== $v && self::nf($v); \Agreed\shown($v); }
 static function i(string|false|null $v): void { null !== $v ? self::nf($v) : null; \Agreed\shown($v); }
 static function j(string|false|null $v): void { if (null !== $v) { self::nf($v); } \Agreed\shown($v); }
}
