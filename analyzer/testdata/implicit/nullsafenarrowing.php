<?php
namespace Nullsafenarrowing;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class V { public ?V $v = null; public ?int $n = null; public int $i = 1; /** @var array<string, int>|null */ public ?array $arr = []; public function m(): ?V { return $this->v; } }
class U {
  public function a(?V $o): void {
    if (isset($o?->n)) { show($o); show($o->n); show($o?->n); }
    if (isset($o?->v?->n)) { show($o); show($o->v); show($o->v->n); }
    if (isset($o?->v->n)) { show($o); show($o->v); }
    if (isset($o?->arr['x'])) { show($o); show($o->arr); }
    if ($o?->n) { show($o); show($o->n); }
    if ($o?->n !== null) { show($o); show($o->n); }
    if ($o?->n === 5) { show($o); show($o->n); }
    if ($o?->m()?->n !== null) { show($o); }
    if (!empty($o?->n)) { show($o); show($o->n); }
    if (isset($o?->n) && $o->i) { }
    if (!isset($o?->n)) { show($o); return; }
    show($o);
  }
}
