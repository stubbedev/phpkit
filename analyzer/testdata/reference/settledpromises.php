<?php
namespace Settledpromises;
class P {
  /** @var list<string>|null */ private ?array $h = [];
  /** @var list<string>|null */ private ?array $hb = [];
  /** @param mixed $value */
  function settle($value): void {
    $handlers = $this->h; $before = $this->hb;
    if (!$handlers) { return; }
    if ($value instanceof P && rand(0,1) === 1) {
      if ($value->h === []) { $value->h = $handlers; }
      elseif (count($value->h) + count($value->hb) < count($handlers) + count($before)) {
        echo 1;
      }
    }
  }
  function b(P $value): void {
      if (count($value->h) + count($value->hb) < 4) {
        echo 1;
      }
      if (count($value->h) + 3 < 4) {
        echo 1;
      }
      if (count($value->h) < 4 + count($value->hb)) {
        echo 1;
      }
  }
}
