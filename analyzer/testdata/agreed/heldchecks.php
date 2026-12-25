<?php
namespace Agreed\Heldchecks;
interface Sub {} class Button implements Sub { /** @var list<int> */ public array $onClick = []; }
class Form { private Sub|bool $by = false; /** @var list<int> */ public array $ok = [];
 public function set(Sub $by): void { $this->by = $by; }
 public function a(): void { $h = $this->by === true; if ($this->by instanceof Button) { if (!$h) { echo count($this->by->onClick); } } }
 public function b(): void { $h = $this->by === true; if ($this->by instanceof Button) { $h = $h || count($this->by->onClick); echo count($this->by->onClick); } echo $h ? 1 : 2; }
 public function c(Sub|bool $by): void { $h = $by === true; if ($by instanceof Button) { if (!$h) { echo count($by->onClick); } } }
 public function d(Sub|bool $by): void { $h = count($this->ok) || $by === true; if ($by instanceof Button) { $h = $h || count($by->onClick); } echo $h ? 1 : 2; }
 public function e(Sub|bool $by): void { $h = $by === true; if (!$h) { \Agreed\shown($by); } else { \Agreed\shown($by); } } }
function known(?int $q): void { if (rand()) { $pv = 'x'; $a1 = 1; }
 $is = isset($pv); if ($is) { echo $pv; }
 $two = isset($pv, $a1); if ($two) { echo $a1, $pv; }
 $no = !isset($pv); if (!$no) { echo $pv; }
 $nul = isset($q) && isset($a1); if ($nul) { echo $a1, $q + 1; } echo $q; }
function lost(): void { if (rand()) { $pv = 'x'; } $is = isset($pv); if (rand()) { unset($pv); } if ($is) { echo $pv; } }
/** @param array<string, string> $attrs */
function looped(array $attrs): string { if (rand()) { $pv = 'x'; } $is = isset($pv); $t = ''; if ($is) { $t .= $pv; } foreach ($attrs as $a) { if ($is) { $t .= $pv; } else { $t .= $a; } } return $t; }
