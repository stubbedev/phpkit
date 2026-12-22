<?php
namespace Mixeddestructuring;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class U {
  /** @var array */ public $doc = [];
  /** @return array */
  function r() { return [1]; }
  public function a() {
    show($this->doc['b']);
    [$x, $y] = $this->r(); show($x);
    $q = $this->r(); show($q['b']);
    [$x, $y] = $q; show($x);
  }
}
