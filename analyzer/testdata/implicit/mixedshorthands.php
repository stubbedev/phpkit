<?php
namespace Mixedshorthands;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  public function c($im, mixed $m, ?array $n): void {
    $d = $im ?: []; show($d); echo $d[0];
    $d = $im ?: [1]; show($d); echo $d[0];
    $d = $im ?: 0; show($d);
    $d = $im ?: null; show($d);
    $d = $im ?: false; show($d);
    $d = $im ?? []; show($d); echo $d[0];
    $d = $n ?: []; show($d); echo $d[0];
    if ($im) { $d = $im; } else { $d = 0; } show($d);
    if ($im !== null) { $d = $im; } else { $d = null; } show($d);
    if (!is_string($im)) { $d = $im; } else { $d = 'x'; } show($d);
    if (!is_array($im)) { $d = $im; } else { $d = []; } show($d);
    if (!$im instanceof U) { $d = $im; } else { $d = new U; } show($d);
  }
}
