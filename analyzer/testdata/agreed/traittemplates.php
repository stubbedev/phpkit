<?php
namespace Agreed\Traittemplates;
/** @template T of object */
final class BT { /** @param T $i */ public function __construct(public object $i) { } }
trait TF {
    /** @template T of object
     * @param T $q
     * @return BT<T> */
    public static function m1(object $q): BT {
        /** @var T $r */
        $r = $q;
        return new BT($r);
    }
    /** @template T of object
     * @param T $q
     * @return BT<T> */
    public static function m2(object $q): BT {
        return new BT($q);
    }
}
class A8 { use TF; }
class B8 { use TF; }
/** @template K */
trait TK { /** @var K */ public $k; 
 /** @param K $x
  * @return K */
 function kk($x) { 
/** @var K $y */ $y = $x; $this->k = $y; return $y; } }
class C8 { /** @use TK<int> */ use TK; }
class D8 { use TK; }
/** @template Z */
class E8 { /** @use TK<Z> */ use TK; /** @param Z $z */ function zz($z): void { $this->kk($z); } }
