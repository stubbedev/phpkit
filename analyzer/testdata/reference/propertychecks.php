<?php
namespace Propertychecks;
class P { public int $foo = 1; }
/** @param class-string|object $a
 * @param string|object $b
 * @param object $c
 * @param string|P $d
 * @param object|null $e
 * @param class-string<P>|P $f */
function f($a, $b, $c, $d, $e, $f): void {
  echo $a->foo;
  echo $b->foo;
  echo $c->foo;
  echo $d->foo;
  echo $e->foo;
  echo $f->foo;
  $d->bar; $e->bar;
  $a->foo = 1;
  $b->foo = 1;
  $a->foo['x'] = 1;
  $a->m(); $b->m(); $c->m(); $d->m();
}
