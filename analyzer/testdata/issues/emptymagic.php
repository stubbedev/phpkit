<?php
echo __NAMESPACE__;
echo __CLASS__;
echo __TRAIT__;
echo __FUNCTION__;
echo __METHOD__;
echo __LINE__, __FILE__, __DIR__;
const TOP = __CLASS__;
function magicDefaults(string $a = __FUNCTION__, string $b = __CLASS__, string $c = __METHOD__): void {
  echo __FUNCTION__, __METHOD__, __CLASS__;
  echo __TRAIT__;
  $f = function () { return __FUNCTION__ . __METHOD__; };
  $g = fn() => __FUNCTION__;
  $h = fn() => __CLASS__;
}
$f = function () { return __FUNCTION__; };
$g = fn() => __METHOD__;
$g2 = fn() => __CLASS__;
class MagicC {
  const A = __CLASS__;
  const F = __FUNCTION__;
  const M = __METHOD__;
  const T = __TRAIT__;
  const N = __NAMESPACE__;
  public string $p = __CLASS__;
  public string $q = __METHOD__;
  public function m(string $d = __METHOD__): string { return __METHOD__ . __FUNCTION__ . __CLASS__ . __TRAIT__; }
}
trait MagicT {
  public string $p = __TRAIT__;
  public function m(): string { return __TRAIT__ . __CLASS__; }
}
$an = new class { public function m(): string { return __CLASS__ . __METHOD__; } public string $z = __FUNCTION__; };
interface MagicI { const A = __CLASS__; const T = __TRAIT__; }
enum MagicE: string { case A = __CLASS__; case T = __TRAIT__; case F = __FUNCTION__; }
