<?php
namespace Callbackresults;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @param callable $dc
 * @param callable(): mixed $dm
 * @param \Closure $dcl
 * @param callable-string $cs */
function f($n, callable $c, \Closure $cl, array $a, string $s, int $i, ?\Closure $nc, $dc, $dm, $dcl, $cs, object $ob, \ArrayAccess $aa, \ReflectionProperty $rp): void {
  call_user_func_array($cl, [])->foo();
  call_user_func_array($c, [])->foo();
  call_user_func($c)->foo();
  call_user_func($cl)->foo();
  call_user_func($nc)->foo();
  call_user_func($n)->foo();
  call_user_func($s)->foo();
  call_user_func([$ob, 'x'])->foo();
  $c()->foo();
  $cl()->foo();
  $nc()->foo();
  $n()->foo();
  $s()->foo();
  $dc()->foo();
  $dm()->foo();
  $dcl()->foo();
  $cs()->foo();
  current($a)->foo();
  array_pop($a)->foo();
  unserialize($s)->foo();
  json_decode($s)->foo();
  constant($s)->foo();
  max($a)->foo();
  $aa['x']->foo();
  $rp->getValue()->foo();
  $GLOBALS['x']->foo();
  $ob->foo->foo();
  (include $s)->foo();
  func_get_args()[0]->foo();
  $cl->call($ob)->foo();
  $cl->__invoke()->foo();
  forward_static_call($c)->foo();
  array_reduce($a, $c)->foo();
  iterator_apply($n, $c);
  func_get_arg(0)->foo();
  get_object_vars($ob)['x']->foo();
  $x = new $s(); show($x);
  $x = new $n(); show($x);
  $x = new $i(); show($x);
  $x = new $ob(); show($x);
  $x = new $aa(); show($x);
  $x = new ($b = $s)(); show($x);
  $x = new Unknown(); show($x);
}
