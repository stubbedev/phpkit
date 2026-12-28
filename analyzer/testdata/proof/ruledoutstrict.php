<?php

declare(strict_types=1);

namespace Proof\Ruledoutstrict;

function native(string $s): string { return $s; }
/** @param string $s */
function doc($s): void {}
class P
{
    public string $p = '';

    /** @var string */
    public $d = '';
}

function int(int $i, P $p): void { echo native($i); echo strlen($i); doc($i); $p->p = $i; $p->d = $i; }
function ruled(mixed $v, P $p): void {
    if (is_string($v)) { return; }
    echo native($v);
    echo strlen($v);
    doc($v);
    $p->p = $v;
    $p->d = $v;
}
function retInt(int $i): string { return $i; }
function retRuled(mixed $v): string { if (is_string($v)) { return 'a'; } return $v; }
/** @return string */
function retDoc(mixed $v) { if (is_string($v)) { return 'a'; } return $v; }
function toInt(mixed $v): int { if (is_int($v)) { return 1; } return $v; }
function toArray(mixed $v): int { if (is_array($v)) { return 1; } return count($v); }
function toObject(mixed $v): int { if (is_object($v)) { return 1; } return spl_object_id($v); }
function after(mixed $v): string {
    if (is_string($v)) { return 'string'; }
    echo native($v);
    if (is_int($v)) { return 'int'; }
    return 'other';
}
