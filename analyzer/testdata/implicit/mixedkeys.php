<?php
namespace Mixedkeys;
/** @template T
 * @template K of array-key
 * @template O of object */
class C { /** @var T */ public $t; /** @var K */ public $k; /** @var O */ public $o; /** @var mixed */ public $m;
  /** @param array<string,int> $s
   * @param \ArrayAccess<int,int>|array<int> $aa */
  public function a($i, mixed $e, array $a, array $l, ?array $n, string $str, $im, array|int $ai, $aa, $s, callable $cb, iterable $it, \ArrayObject $ao): void {
    echo $a[$i];
    echo $a[$e];
    echo $a[$this->t]; echo $a[$this->k]; echo $a[$this->o];
    echo $n[$e];
    echo $str[$e];
    echo $e[$e];
    echo $ai[$e];
    echo $aa[$e];
    echo $it[$e];
    echo $ao[$e];
    $a[$e] = 1;
    $a[$e] ??= 1;
    $a[$e][] = 1;
    unset($a[$e]);
    echo isset($a[$e]); echo $a[$e] ?? 1; echo empty($a[$e]);
    $b = [$e => 1]; $b = [$i => 1];
    foreach ($a as $q => $a[$e]) {}
    $a[$e]++; $a[$e] .= 'x';
    [$e => $z] = $a;
    if (\is_scalar($e)) { echo $a[$e]; }
    if (!\is_string($e)) { echo $a[$e]; }
    if ($e !== null) { echo $a[$e]; }
    $und = $a[$nope];
    $x = &$a[$e];
    echo $a[$e]['x'];
    echo $a[$cb];
  }
}
