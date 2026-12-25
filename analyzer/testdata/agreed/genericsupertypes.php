<?php
namespace Agreed\Genericsupertypes;
interface Face {}
interface Other {}
class Base {}
final class Closed {}
class Wrong {}
/** @template T */
class Box extends Base implements Face {}
/** @template T */
final class Sealed extends Base implements Face {}
/** @template T
 * @extends Box<T> */
class Sub extends Box {}
/** @template T */
interface Gen extends Face {}
/** @param Box<int> $b */ function box($b): void {}
/** @param Sealed<int> $b */ function sealed($b): void {}
/** @param Gen<int> $b */ function gen($b): void {}
/** @param Box<int> $b */ function native(Box $b): void {}
/** @param Sub<int> $b */ function sub($b): void {}
/** @param Box<int> $i
 * @param Box<string> $s
 * @param Box $r */
function calls(Base $b, Face $f, Other $o, Closed $c, Wrong $w, Base|Closed $u, ?Base $n, $i, $s, $r, Base&Face $x): void {
  box($b);
  box($f);
  box($o);
  box($c);
  box($w);
  box($u);
  box($n);
  sealed($b);
  sealed($f);
  sealed($o);
  gen($f);
  gen($o);
  gen($b);
  gen($w);
  gen($c);
  native($b);
  sub($i);
  sub($s);
  sub($r);
  sub($b);
  box(new Base);
  gen(new Base);
  box($x);
  box(new \stdClass);
}
/** @return Box<int> */ function made(): Box { return new Base; }
/** @return Box<int> */ function given(Base $b): Box { return $b; }
class Holder { /** @var Box<int> */ public $box; public function set(Base $b): void { $this->box = $b; } }
