<?php
namespace Checkedkeys;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class C { const O = ['a' => 1, 'b' => 2]; const L = [1, 2];
  /** @param array<string,int> $si
   * @param array<int> $l */
  public function a($i, mixed $e, array $a, array $si, array $l, ?array $n): void {
    if (array_key_exists($e, $a)) { show($e); echo $a[$e]; }
    if (array_key_exists($e, $si)) { show($e); echo $si[$e]; }
    if (array_key_exists($e, self::O)) { show($e); }
    if (array_key_exists((string) $e, $si)) { show($e); }
    if (!array_key_exists($e, $si)) { show($e); return; }
    show($e);
  }
  public function b($i, mixed $e, array $a, array $si, array $l, ?array $n, string $s, int|string $is): void {
    if (isset(self::O[$e])) { show($e); }
    if (isset(self::L[$e])) { show($e); }
    if (isset(self::O[$s])) { show($s); }
    if (isset(self::O[$is])) { show($is); }
    if (isset($a[$e])) { show($e); }
    if (isset($si[$e])) { show($e); }
    if (!isset(self::O[$e])) { throw new \Exception(); }
    show($e);
  }
  public function c($i): void {
    $r = [];
    $f = function ($x, $key) use (&$r) { show($r); $r[$key] = $x; show($r); };
    $g = ['f' => function ($x, $key) use (&$r) { show($r); $r[$key] = $x; }];
    $f(1, 2);
    if (!empty($i)) { $h = ['f' => function ($x, $key) use (&$r) { show($r); $r[$key] = $x; }]; }
    return;
  }
  public function d($i, array $commands): void {
    $list = $i ? array_merge([], [new self]) : null;
    $u = array_unique(array_map(function ($n) use (&$list) { show($n); show($list); if (!$list[$n] instanceof C) { $list[$n] = 1; } return 1; }, $commands));
    $u = array_map(function ($n) use (&$list) { echo $list[$n]; }, $commands);
    $u = array_map(function ($n) use ($list) { echo $list[$n]; }, $commands);
  }
}
