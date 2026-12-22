<?php
namespace Excludedbranches;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class Cmd { function n(): string { return 'a'; } }
interface L { function get(mixed $n): Cmd; }
class U {
  private ?L $l = null;
  public function a(Cmd $c, int $i, ?L $l): void {
    if (!$c instanceof Cmd) { $this->l->get(1); }
    if (!$c instanceof Cmd) { $l->get(1); $i->foo(); $c->foo(); }
    if (!is_int($i)) { $l->get(1); }
    if ($i === 'a') { $this->l->get(1); }
    $x = !$c instanceof Cmd ? $this->l->get(1) : 1;
    if ($c instanceof Cmd) { echo 1; } else { $this->l->get(1); }
    if (!($c instanceof Cmd)) { $z = [1]; echo $z[3]; }
  }
  /** @param non-empty-array<Cmd>|null $c */
  public function b(?array $c, mixed $m): void {
    if (!$c[$m] instanceof Cmd) { show($c); show($c[$m]); $this->l->get(1); }
    if (!$c[$m] instanceof Cmd) { $c[$m] = $this->l->get(1); $this->l->get(2); }
    show($c);
  }
}
