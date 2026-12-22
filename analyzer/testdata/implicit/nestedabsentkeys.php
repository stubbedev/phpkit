<?php
namespace Nestedabsentkeys;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
/** @param array<int, array> $rows @param array<int,string> $s*/
function a2(array $rows, array $s, int $k, $m): void {
    $u = [];
    foreach ($s as $lk => $row) {
          if (!\array_key_exists($k, $u) || !\array_key_exists($lk, $u[$k])) { $u[$k][$lk] = $rows; }
          show($u);
          $u[$k][$lk][$m] = $row;
          show($u);
    }
}
function a3(array $rows, array $s, int $k, $m, int $lk): void {
    $u = [];
    foreach ($s as $row) {
          if (!\array_key_exists($k, $u) || !\array_key_exists($lk, $u[$k])) { $u[$k][$lk] = []; }
          show($u);
          $u[$k][$lk][$m] = 1;
          show($u);
    }
}
function a4(array $rows, array $s, int $k, $m, int $lk, bool $b): void {
    $u = [];
    foreach ($s as $row) {
          if (!\array_key_exists($k, $u)) { $u[$k][$lk] = []; }
          show($u);
          $u[$k][$lk][$m] = 1;
          show($u);
    }
}
function a5(array $rows, array $s, int $k, $m, int $lk, bool $b): void {
    $u = [];
    show($u);
}
