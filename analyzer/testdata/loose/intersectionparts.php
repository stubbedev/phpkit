<?php
namespace Loose\Intersectionparts;
interface Rows {}
class RowList implements Rows { public function toArray(): array { return []; } }
interface Statement {}
/** @param Statement|RowList $r */
function narrowed($r): array { if ($r instanceof Rows) { return $r->toArray(); } return []; }
/** @param (Statement&Rows)|RowList $r */
function documented($r): array { return $r->toArray(); }
/** @param Statement|RowList $r */
function plain($r): array { return $r->toArray(); }
/** @param Statement&Rows $r */
function nowhere($r): array { return $r->toArray(); }
/** @param array<int>|object $c */
function forgotten($c): void { unset($c->u); }
/** @param array<int>|object $c */
function chosen($c): void { $m = method_exists($c, 'handle') ? 'handle' : '__invoke'; $c->$m(); $c->{$m}(); }
