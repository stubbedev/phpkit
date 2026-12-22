<?php
namespace Partialcalls;
class R { private function priv(): void {} public static function st(): int { return 1; } public function f(int $a): int { return $a; } /** @deprecated */ public function dep(): void {} }
abstract class Ab { abstract public static function abs(): void; }
function a(?R $r, R $q, $m, int $i, R|int $u, object $o): void {
  $x = $r->f(...); $x = $q->nope(...); $x = $q->priv(...); $x = $m->f(...); $x = $i->f(...); $x = $u->f(...); $x = $o->f(...); $x = $q->dep(...);
}
