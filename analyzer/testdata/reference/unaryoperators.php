<?php
namespace Unaryoperators;
use function PHPStan\dumpType;
class C {
  private static array $rt = [];
  public $un;
  public array $na = [];
  function a(string $k, array $pa, $pu, string|false $sf, int $i): void {
    dumpType(self::$rt); dumpType(self::$rt[$k]); dumpType(self::$rt[$k][$k]); dumpType(self::$rt[$k][$k] ?? null);
    $r = self::$rt[$k][$k] ?? null; dumpType($r);
    dumpType($this->un); dumpType($this->un[$k] ?? null); dumpType($this->na[$k] ?? null); dumpType($pa[$k] ?? null); dumpType($pu['x'] ?? null);
    dumpType($pa[$k] ?? 5);
    if (null !== ($q = self::$rt[$k][$k] ?? null)) { dumpType($q); }
    $r ??= ['a' => 'b'][$k] ?? null; dumpType($r);
  }
  /** @param array<int>|false $f
   * @param array<int>|null $n
   * @param array<int>|string $s
   * @param list<int> $l
   * @param non-empty-list<string> $ne
   * @param array{a: int, b: string} $sh
   * @param array<string, int> $si */
  function u($f, $n, $s, array $l, array $ne, array $sh, array $si, int $i): void {
    unset($f[1]); dumpType($f);
    unset($n[1]); dumpType($n);
    unset($s[1]); dumpType($s);
    $x = $l; $r = array_splice($x, 0, 2); dumpType($x); dumpType($r);
    $x = $ne; array_splice($x, 0, 2); dumpType($x);
    $x = $ne; array_splice($x, 0, 0, ['a']); dumpType($x);
    $x = $ne; array_splice($x, 1, 0, [5]); dumpType($x);
    $x = $sh; array_splice($x, 0, 1); dumpType($x);
    $x = $si; array_splice($x, $i, 1, 'z'); dumpType($x);
    $x = $si; array_splice($x, $i); dumpType($x);
    $x = $ne; array_splice($x, 0, $i, $l); dumpType($x);
    $x = [1, 2, 3]; array_splice($x, 1, 1); dumpType($x);
    $x = $l; array_splice($x, 1, 1, $ne); dumpType($x);
    $x = [1, 2, 3]; array_splice($x, 1, 1, ['q', 'r']); dumpType($x);
    $x = $ne; $r = array_splice($x, -1); dumpType($x); dumpType($r);
  }
  /** @param array-key $k
   * @param string|int $m */
  function n($k, $m, string $s, float $f, bool $b, array $arr): void { dumpType(~$k); dumpType(~$m); dumpType(~$s); dumpType(~$f); foreach ($arr as $kk => $_) { dumpType(~$kk); dumpType(-$kk); dumpType(+$kk); dumpType($kk & 5); dumpType($kk + 1); } dumpType(~$b); }
}
