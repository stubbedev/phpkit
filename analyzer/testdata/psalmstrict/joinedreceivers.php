<?php
namespace JoinedReceivers;
class Q { public function foo(): int { return 1; } } class R {}
/** @param Q|mixed $l */
function g($l, bool $b): void { if (!$l instanceof Q && !is_array($l)) { $l = [$l]; } foreach ($l as $m) { $m->bar(); $m->foo(); } }
/** @param Q|mixed $l */
function h($l, bool $b): void { if (!$l instanceof Q) { $l->bar(); } if ($l !== null) { $l->bar(); } if ($l) { $l->bar(); }  if (!is_array($l)) { $l->bar(); }  }
/** @param Q|mixed $l */
function i($l, bool $b): void { $l->bar(); $l->foo(1); $x = $l->foo(); $l->zip; Q::bar($l); if ($l instanceof R) { $l->bar(); } if ($l instanceof Q) { $l->bar(); } }
