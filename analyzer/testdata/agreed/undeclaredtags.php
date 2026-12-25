<?php
namespace Agreed\Undeclaredtags;
class Tok { public int $line = 1; }
class Tag extends Tok { /** @var array<string> */ public array $attr = []; }
function f(mixed $value, Tok $t): void {
    if ($value instanceof Tok) {
        if (!empty($value->attr)) { $s = clone $value; $s->attr = []; echo $s->line; }
    }
    if (!empty($t->attr)) { $s = clone $t; $s->attr = []; \Agreed\shown($s->attr); }
    if (isset($t->attr)) { $s = clone $t; $t->attr = []; $s->attr; }
}
