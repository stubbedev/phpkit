<?php
namespace Checks\TraitPropertyNames;
trait Dyn {
  public function set(mixed $v): void { foreach (['w', 's'] as $n) { $this->{$n} = $v; } }
}
trait DynRead {
  public function get(): mixed { foreach (['w', 'u'] as $n) { if (rand(0, 1)) { return $this->{$n}; } } return 1; }
}
trait IntName {
  public function get(int $n): mixed { return $this->{$n}; }
}
class A {
  use Dyn;
  private int $w = 0;
  private int $u;
  private int $r = 1;
  private string $s = '';
  public function m(): int { $this->w = 1; $this->s = 'a'; return $this->r; }
}
class B {
  use DynRead;
  private int $w = 0;
  private int $u;
  private int $z = 0;
  public function m(): void { $this->w = 1; }
}
class C {
  use IntName;
  private int $w = 0;
  private int $u;
}
class E {
  private int $w = 0;
  private int $u;
  private int $z = 0;
  public function m(): mixed { foreach (['w', 'u'] as $n) { if (rand(0, 1)) { return $this->{$n}; } } return 1; }
}
