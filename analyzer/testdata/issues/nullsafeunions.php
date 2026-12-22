<?php

namespace App\NullsafeUnions;

class H { public $untyped; /** @var array{a: int} */ public array $shape = ['a' => 1]; public ?H $next = null; public function m(): int { return 1; } }
class B { public int $x = 1; public function k(): int { return 2; } }
function n(H|B|null $hb, ?H $h, B|H $n): void {
    \strlen($hb?->shape);
    \strlen($hb?->m());
    \strlen($hb?->x);
    \strlen($hb?->k());
    \strlen($hb?->nope);
    \strlen($hb?->nope());
    \strlen($h?->shape);
    \strlen($n->m());
    \strlen($n->shape);
    \strlen($hb?->next->shape);
    \strlen($hb?->next?->shape);
}
