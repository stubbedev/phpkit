<?php
namespace Magicreads;
class G { public int $real = 1; private int $priv = 1; public function __get(string $n): int { return 1; } }
class S { public function __set(string $n, int $v): void {} }
class GS extends G { public function __set(string $n, int $v): void {} }
#[\AllowDynamicProperties] final class FD { public function __get(string $n): int { return 1; } }
#[\AllowDynamicProperties] class D { }
/** @property int $doc */
class P { public function __get(string $n): int { return 1; } }
trait T { public function __get(string $n): int { return 1; } function f(): void { echo $this->magic; } }
class UT { use T; }
class St extends \stdClass { public function __get(string $n): int { return 1; } }
function a(G $g, S $s, GS $gs, FD $fd, D $d, P $p, UT $ut, St $st, G|P $u, ?G $n): void {
  $g->magic = 1;
  $s->magic = 1; echo $s->magic;
  $gs->magic = 1; echo $gs->magic;
  echo $fd->magic; $fd->magic = 2;
  echo $d->magic; $d->magic = 2;
  echo $p->magic; echo $p->doc;
  echo $ut->magic;
  echo $u->magic; echo $u->doc;
  echo $n->magic;
  echo $n?->magic;
  echo $g->magic ?? 1; echo isset($g->m2); echo empty($g->m2);
  if (isset($g->m3)) { echo $g->m3; }
  $g->arr['x'] = 1; unset($g->magic);
  if (property_exists($g, 'pe')) { echo $g->pe; }
  $q = $g->magic->foo;
  $name = 'magic'; echo $g->$name;
}
