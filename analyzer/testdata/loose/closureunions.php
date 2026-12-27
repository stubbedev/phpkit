<?php
namespace Loose\ClosureUnions;
class M { public function add(int $i): static { return $this; } }
class O { public function other(): void {} }
function u(\Closure|M $b, \Closure|M|null $c, \Closure|O $h, ?\Closure $n): void {
 $b->add(1);
 $c->add(1);
 $h->add(1);
 $n->add(1);
 $b->__invoke();
 $b->bindTo(null);
}
