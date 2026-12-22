<?php
namespace Flippedarrays;
final class Nothing {}
/** @param Nothing $type */
function show($type): void {}
class Cmd { function n(): string { return 'a'; } }
interface L { /** @return string[] */ function names(): array; function get(string $n): Cmd; }
class U {
  /** @var array<string, Cmd> */ private array $c = []; private ?L $l = null;
  /** @param string[] $cs */
  public function a(array $cs, array $any): void {
    show(array_merge(array_flip($this->l->names()), $this->c));
    show(array_flip($this->l->names()));
    if (count($cs) > 1) {
      $list = $this->l ? array_merge(array_flip($this->l->names()), $this->c) : $this->c;
      show($list);
      $cs = array_unique(array_filter($cs, function ($n) use (&$list, $cs, &$al) {
        show($list);
        if (!$list[$n] instanceof Cmd) { $list[$n] = $this->l->get($n); }
        show($list);
        return true;
      }));
      show($list);
    }
    show($list);
    if (count($cs) > 1) {
      $q = array_unique(array_map(function ($n) use (&$list) { show($list); if (!$list[$n] instanceof Cmd) { $list[$n] = $this->l->get($n); } return $list[$n]->n(); }, $any));
    }
  }
}
