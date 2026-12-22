<?php
namespace Agreed\Valueclassstrings;
class A {
 /** @template T
  * @psalm-assert !false $value
  * @param T|false $value
  * @return T */ static function notFalse(mixed $value): mixed { return $value; }
 /** @template T
  * @param mixed|array<string,T> $a
  * @psalm-assert array<string,T> $a
  * @psalm-assert !empty $a
  * @return array<string, T> */ static function nonEmptyMap($a): array { return $a; }
 /** @template T of object
  * @psalm-assert T $value
  * @param class-string<T> $class
  * @return T */ static function inst(mixed $value, mixed $class): object { return $value; }
 /** @template T of object|null
  * @param class-string<T> $c
  * @param class-string<T|null> $d
  * @param iterable<class-string<T>> $e */ static function c($v, $c, $d, $e): void { static::inst($v, $c); \Agreed\shown($v); static::inst($v, $d); foreach ($e as $f) { static::inst($v, $f); } \Agreed\shown($c); }
 /** @template T of object|string
  * @param class-string<T> $c */ static function e($v, $c): void { static::inst($v, $c); }
 /** @param class-string<\DateTime|null> $c
  * @param class-string<int> $d */ static function f($v, $c, $d): void { \Agreed\shown(static::inst($v, $c)); static::inst($v, $d); \Agreed\shown($c); \Agreed\shown($d); }
}
class LC { public object $state; private $s2; private object $s3;
 function __construct() { $this->state = $s = new class { public array $cache = []; }; $this->s3 = $s;   }
}
