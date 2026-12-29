<?php
namespace GuardedDefines;
function guarded(): void { if (!defined('GUARDED')) { define('GUARDED', 1); } }
function g2(): void { defined('G2') || define('G2', 1); }
function g3(): void { if (defined('G3')) { return; } define('G3', 1); }
class K { public function f(): void { if (!defined('KF')) { define('KF', 1); } $n = 'dyn'; if (!defined($n)) { define($n, 1); } } }
function g4(): void { if (!defined('OTHER')) { define('G4', 1); } }
function g5(): void { if (defined('G5')) { define('G5', 1); } }
define('ONCE', 1);
