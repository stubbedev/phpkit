<?php
namespace Agreed\Undeclaredcopies;
class Tok { public int $line = 1; }
function f(Tok $t): void {
    if (isset($t->attr)) {
        $t->attr = [];
    }
    if (isset($t->attr)) {
        $u = $t;
        echo $u->attr;
        $u->attr = 4;
    }
    if (isset($t->attr)) {
        $s = clone $t;
        echo $s->attr;
        $s->attr = 5;
        echo $s->attr;
        $s->other = 5;
        $t->other = 5;
        echo $t->other;
    }
    if (!empty($t->attr)) { $s = clone $t; $s->attr = [];
        \Agreed\shown($s->attr);
    }
    if (property_exists($t, 'attr')) { $s = clone $t; $s->attr = []; echo $t->attr; $t->attr = 3; }
}
