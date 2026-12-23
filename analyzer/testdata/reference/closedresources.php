<?php

namespace Closedresources;

/** @param resource $r */
function a($r): void { $x = is_resource($r); if ($x) { echo 1; } if (is_resource($r)) { echo 2; } }
/** @param resource $r */
function b($r): void { if (!is_resource($r)) { return; } if (is_resource($r)) { echo 1; } fclose($r); if (is_resource($r)) { echo 2; } }
function c(mixed $r): void { if (!is_resource($r)) { return; } if (is_resource($r)) { echo 1; } fclose($r); if (is_resource($r)) { echo 2; } }
class D { /** @var resource */ private $r;
 function d(): void { if (!is_resource($this->r)) { return; } $this->e(); if (is_resource($this->r)) { echo 2; } }
 function f(): void { if (!is_resource($this->r)) { return; } fclose($this->r); if (is_resource($this->r)) { echo 2; } }
 function g(): void { if (!is_resource($this->r)) { return; } $x = $this->r; fclose($x); if (is_resource($this->r)) { echo 2; } }
 function e(): void { fclose($this->r); }
}
function h(mixed $r): void { if (!is_resource($r)) { return; } $x = $r; fclose($x); if (is_resource($r)) { echo 2; } }
function i(mixed $r): void { if (!is_resource($r)) { return; } fwrite($r, 'a'); if (is_resource($r)) { echo 2; } }
function j(mixed $r): void { if (!is_resource($r)) { return; } strlen('a'); if (is_resource($r)) { echo 2; } k(); if (is_resource($r)) { echo 3; } }
function k(): void {}
