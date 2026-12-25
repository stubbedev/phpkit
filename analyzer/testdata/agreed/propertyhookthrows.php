<?php
namespace Agreed\Propertyhookthrows;
class Open { public int $q = 1; public readonly int $r; private int $p = 1; final public int $f = 1; protected int $o = 1;
 public function own(): mixed { try { $line = 5; $a = $this->p; } catch (\Error $e) { echo $line; $a = null; } return $a; }
 public function inherited(): mixed { try { $line = 5; $a = $this->o; } catch (\Error $e) { echo $line; $a = null; } return $a; } }
final class Closed { public int $q = 1; }
class Hooked { public int $h { get => throw new \Error('hook'); } }
function open(Open $o): mixed { try { $line = 5; $a = $o->q; } catch (\Error $e) { echo $line; $a = null; } return $a; }
function nullsafe(?Open $o): mixed { try { $line = 5; $a = $o?->q; } catch (\Error $e) { echo $line; $a = null; } return $a; }
function unfinalized(Open $o): mixed { try { $line = 5; $a = $o->f; } catch (\Error $e) { echo $line; $a = null; } return $a; }
function closed(Closed $o): mixed { try { $line = 5; $a = $o->q; } catch (\Error $e) { echo $line; $a = null; } return $a; }
function hooked(Hooked $o): mixed { try { $line = 5; $a = $o->h; } catch (\Error $e) { echo $line; $a = null; } return $a; }
function before(Open $o): void { try { echo $o->q; $line = 5; } finally { echo $line; } }
class Wide { public int $q = 1; /** @var array<int> */ public array $l = []; private int $p = 1; public final int $f = 1; static int $s = 1; public ?Wide $n = null;
 public function own(): void { try { $line = 5; $this->p = 2; } catch (\Error $e) { echo $line; } } }
class Hooks { public int $h { set { throw new \Error('hook'); } } public int $g { get => 1; } public int $v = 1 { set { $this->v = $value; } }  }
function written(Wide $o): void { try { $line = 5; $o->q = 2; } catch (\Error $e) { echo $line; } }
function compound(Wide $o): void { try { $line = 5; $o->q += 2; } catch (\Error $e) { echo $line; } }
function step(Wide $o): void { try { $line = 5; $o->q++; } catch (\Error $e) { echo $line; } }
function offset(Wide $o): void { try { $line = 5; $o->l[] = 2; } catch (\Error $e) { echo $line; } }
function statics(Wide $o): void { try { $line = 5; Wide::$s = 2; } catch (\Error $e) { echo $line; } }
function throwing(Hooks $o): void { try { $line = 5; $o->h = 2; } catch (\Error $e) { echo $line; } }
function hooked2(Hooks $o): void { try { $line = 5; $o->v = 2; } catch (\Error $e) { echo $line; } }
function dynamic(object $o, string $p): void { try { $line = 5; $o->$p = 2; } catch (\Error $e) { echo $line; } }
function unknown(object $o): void { try { $line = 5; $o->p = 2; } catch (\Error $e) { echo $line; } }
function deep(Wide $o): void { try { $line = 5; $o->n->q = 2; } catch (\Error $e) { echo $line; } }
function listed(Wide $o): void { try { $line = 5; [$o->q] = [2]; } catch (\Error $e) { echo $line; } }
function ref(Wide $o): void { try { $line = 5; $x = &$o->q; } catch (\Error $e) { echo $line; } echo $x; }
