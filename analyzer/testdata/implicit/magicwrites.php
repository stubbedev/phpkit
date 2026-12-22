<?php
namespace Magicwrites;
trait T { public function __get(string $n): int { return 1; } public function f(): void { echo $this->magic; } }
class UT { use T; }
trait T2 { public function f(): void { echo $this->magic; } }
class UT2 { use T2; public function __get(string $n): int { return 1; } }
class G { public function __get(string $n): int { return 1; }  public function f(): void { echo $this->magic; }  }
function a(G $g): void { $g->magic = 1; echo $g->magic; $g->magic++; $g->magic .= 'x'; }
function b2(G $g): void {$g->magic .= 'x'; }
function c(G $g): void { if ($g->magic) { echo $g->magic; }  if ($g->mm === 1) { echo $g->mm; } if (is_int($g->mn)) { echo $g->mn; } }
