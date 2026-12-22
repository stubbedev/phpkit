<?php
namespace Rawgenericatoms;
use function PHPStan\dumpType;
/** @template TV = mixed 
 */
interface D {}
/** @template TV 
 */
interface N {}
/** @template TV of \Countable 
 */
interface C {}
/** @template T
 * @param T|D<T> $x
 * @return T 
 */
function d($x) { throw new \Exception; }
/** @template T
 * @param T|N<T> $x
 * @return T 
 */
function n($x) { throw new \Exception; }
/** @template T of \Countable
 * @param T|C<T> $x
 * @return T 
 */
function c($x) { throw new \Exception; }
/** @template T
 * @param D<T> $x
 * @return T 
 */
function d1($x) { throw new \Exception; }
/** @template T
 * @param N<T> $x
 * @return T 
 */
function n1($x) { throw new \Exception; }
/** @template T
 * @param list<T|D<T>> $x
 * @return T 
 */
function dl($x) { throw new \Exception; }
class I implements D {}
/**
 * @param D|null $dn
 * @param N|null $nn
 * @param C|\ArrayObject<int,int> $cn
 * @param D $dd
 * @param N $nd
 * @param D|int $di
 * @param list<D|null> $l
 * @param I|null $i
 * @param D<int>|null $g 
 */
function t($dn, $nn, $cn, $dd, $nd, $di, $l, $i, $g): void {
 dumpType(d($dn)); dumpType(d($dd)); dumpType(d($di)); dumpType(d($i)); dumpType(d($g));
 dumpType(n($nn)); dumpType(n($nd));
 dumpType(c($cn));
 dumpType(d1($dd)); 
 dumpType(n1($nd));
 dumpType(dl($l));
}
