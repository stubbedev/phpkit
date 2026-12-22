<?php
namespace Unsetshapes;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class K {
  /** @param array<int> $xs */
  public function a(array $xs, int $i): void {
    $f = [];
    show($f);
    $f = [];
    $f = [];
    $f['j'] = ($f['j'] ?? 0) + 1; show($f);
    $f = ['k' => 1];
    $f = ['k' => 1];
    if (!isset($f['j'])) { $f['j'] = 1; } $f['j']++; show($f);
    $f = [];
    if (!empty($f['j'])) { $f['j']++; } else { $f['j'] = 5; } show($f);
    $f = [];
    $f = null;
    if (isset($f['j'])) { $f['j']++; } else { $f['j'] = 5; } show($f);
  }
}
