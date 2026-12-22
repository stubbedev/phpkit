<?php
namespace Agreed\Arraycolumns;
class A1 { /** @var callable */ public const E = [self::class, 'e'];
 public const F = [self::class, 'e'];
 function f(): bool|callable { return static::E; }
 /** @return static::E|bool */ function g() { return static::E; }
}
class A2 {
 /** @template T
  * @param \Closure(): T $a
  * @return T */
 private function tf(\Closure $a): mixed { return $a(); }
 static function inst(): static { return new static; }
 function rc(\DateTimeInterface|string|null $date): self { \Agreed\shown($this->tf(static fn () => static::inst())); return $date instanceof self ? $date : $this->tf(static fn () => static::inst()); }
}
trait T3 { function rc(\DateTimeInterface|string|null $date): self { \Agreed\shown($date instanceof self ? $date : null); return $date instanceof self ? $date : $this->tf(static fn () => static::inst()); }
 private function tf(\Closure $a): static { return $a(); } static function inst(): static { return new static; }
 /** @param mixed $o */ function to($o = null, $s = null) { if (!$s && !$o) { $s = 1; } \Agreed\shown($o); $this->rc($o); }
}
class A3 extends \DateTime { use T3; }
interface I3 extends \DateTimeInterface { function rc(\DateTimeInterface|string|null $date): self; }
class A4 {
 /** @return list<array{name: string, schema: string|null, s: string}> */ function gt() { return []; }
 /** @return list<string> */ function gl(bool $q) { \Agreed\shown(array_column($this->gt(), $q ? 's' : 'name')); \Agreed\shown(array_column($this->gt(), $q ? 's' : 'schema'));  \Agreed\shown(array_column($this->gt(), 's', $q ? 's' : 'schema')); return array_column($this->gt(), $q ? 's' : 'name'); }
 function kk(array $path, $u): void { $relation = array_shift($path); \Agreed\shown($relation); \Agreed\shown(key($relation)); $name = explode(':', key($relation)); if (is_string(reset($relation))) { \Agreed\shown($relation); }
  \Agreed\shown(count($u ?? [])); $z = 1 === count($u ?? []) ? substr(key($u), 1 + (strrpos(key($u), ':') ?: -1)) : null; }
}
class A5 {
 /** @template T of array<int, string>|\ArrayObject<int, string>
  *  @param T $v
  * @return T */
 protected function sb(array|\ArrayObject $v): array|\ArrayObject { return $v; }
 /** @return array<string> */ function vis() { return ['a']; }
 function r(): string { \Agreed\shown($this->sb(array_map(function ($l, $k) { return "a$l"; }, $v = $this->vis(), array_keys($v)))); \Agreed\shown(array_map(function ($l, $k) { return "a$l"; }, $v = $this->vis(), array_keys($v)));
 return implode(PHP_EOL, $this->sb(array_map(function ($l, $k) { return "a$l"; }, $v = $this->vis(), array_keys($v)))); }
}
