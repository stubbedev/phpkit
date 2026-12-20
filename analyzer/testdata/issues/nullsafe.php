<?php
namespace App\Nullsafe;

class P { public ?string $help = null; public function m(): int { return 1; } }
function f(P $p, ?P $q): void {
    echo $p?->m();
    echo $q?->m();
    echo $q?->help ?? 'x';
    echo $p?->help ?? 'y';
}
