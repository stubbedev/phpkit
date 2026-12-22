<?php

namespace App\AliasScopes;

class Src {}
/** @phpstan-type Row array{id: int}
 * @phpstan-type Gen<T> array{g: T} */
class Own {
  /** @param mixed $x */
  public function m($x, mixed $y): void {
    /** @var Row $x */
    \strlen($x);
    /** @var list<Row> $y */
    \strlen($y);
    foreach ($y as $r) { \strlen($r['id']); }
    /** @var Gen<int> $y */
    \strlen($y);
    $f = function () { /** @var Row $z */ $z = \json_decode(''); \strlen($z); };
    $g = /** @param Row $q */ function ($q): void { \strlen($q); };
  }
  /** @phpstan-type Two array{t: One}
   * @phpstan-type One array{o: int}
   * @param Two $a
   * @phpstan-return One */
  public function fwd($a) { \strlen($a); /** @var One $b */ $b = $a['t']; \strlen($b); return ['o' => 'x']; }
  /** @param One $a */
  public function leak($a): void { }
}
/** @phpstan-import-type Row from Own as R2 */
trait Tr { public function tm(mixed $x): void { /** @var R2 $x */ \strlen($x); } }
class UseTr { use Tr; }
/** @phpstan-type Fn array{f: int}
 * @phpstan-import-type Row from Own
 * @template T of Fn
 * @param T $a
 * @param Row $r */
function fn1($a, $r, mixed $m): void { \strlen($a); \strlen($r); /** @var Fn $m */ \strlen($m); }
fn1(['f' => 'x'], ['id' => 'y'], 1);
$n = new /** @phpstan-type Cell array{c: int} */ class { /** @var Cell */ public array $q = ['c' => 1]; public function m(mixed $x): void { /** @var Cell $x */ \strlen($x); } };
