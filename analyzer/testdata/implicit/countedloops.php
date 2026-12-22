<?php
namespace Countedloops;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  public function t(string $code): void {
    $orig = token_get_all($code);
    $n = count($orig);
    for ($i = 0; $i < $n; $i++) {
      $token = $orig[$i];
      if (is_string($token)) { continue; }
      $id = $token[0];
      show($token);
      if ($id === 5 && $i + 1 < $n && $orig[$i + 1][0] === T_WHITESPACE) {
        $orig[$i + 1][1] = 'a' . $orig[$i + 1][1];
        show($orig);
        $orig[$i + 1][2]--;
        show($orig);
        continue;
      }
      for ($j = $i + 1; $j < $n; $j++) { if ($orig[$j][0] !== 5) { break; } }
      show($orig);
      if ($id) { $j--; }
      show($i);
      show($j);
      if ($j > $i + 1) { $i = $j - 1; continue; }
    }
    show($orig);
  }
  public function u(string $code): void {
    $orig = token_get_all($code);
    $n = count($orig);
    for ($i = 0; $i < $n; $i++) {
      $token = $orig[$i];
      if (is_string($token)) { continue; }
      show($token);
      if ($token[0] === 5 && $i + 1 < $n && $orig[$i + 1][0] === T_WHITESPACE) {
        $orig[$i + 1][1] = 'a' . $orig[$i + 1][1];
        $orig[$i + 1][2]--;
        show($orig);
      }
    }
    show($orig);
  }
}
