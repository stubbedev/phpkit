<?php
namespace Agreed\Constantkeys;
class K { const A = 'a', B = 'b', N = 5, S = '7';
 const M = [self::A => 1, self::B => 'x']; const L = [self::N => 1, 'z' => true, 9 => null]; const D = [self::S => 1, 'q', self::A => 2]; const E2 = [E::X->value => 1]; const G = [Other::P => 'o', self::A => 3]; const Q = [self::A => 1, 'a' => 2]; const R = [\PHP_INT_SIZE => 1, \E_ALL => 2];
 public array $p = [self::A => 1, self::B => 2]; private static $ps = [self::A => true, self::N => null];
 const NEST = [self::A => [self::B => 1]];
 /** @param 5|9 $n
  * @param int<1,8> $r
  * @param 'a'|'z' $z */
 function f(string $s, int $i, $n, $r, $z, $m): void {
 \Agreed\shown(self::M[$s]); \Agreed\shown(self::L[$s]); \Agreed\shown(self::L[$i]); \Agreed\shown(self::L[$n]); \Agreed\shown(self::L[$r]); \Agreed\shown(self::L[$z]); \Agreed\shown(self::L[$m]); \Agreed\shown(self::NEST[$s][$s]); \Agreed\shown(self::M[self::A]);
 foreach (self::M as $k => $v) { \Agreed\shown($k); \Agreed\shown($v); }
    echo self::M['nope']; echo self::M[$s]; }
}
class Other { const P = 'p'; }
enum E: string { case X = 'x'; }
class K2 extends K { const A = 'aa'; function g(): void { \Agreed\shown(self::M); \Agreed\shown(static::M); \Agreed\shown(parent::M); } }
