<?php
namespace Agreed\Repeatedconditions;
class Fa { private bool $b = false; public function ok(): bool { return $this->b; }
 public function a(string $f): int { if (str_contains($f, '*')) { $x = 1; } echo 2; if (str_contains($f, '*')) { return $x; } return 0; }
 public function b(): int { if ($this->b) { $x = 1; } echo 2; if ($this->b) { return $x; } return 0; }
 public function c(): int { if ($this->b) { $x = 1; } $this->b = true; if ($this->b) { return $x; } return 0; }
 public function d(string $f): int { if (str_contains($f, '*')) { $x = 1; } $f = 'b'.$f; if (str_contains($f, '*')) { return $x; } return 0; }
 public function e(): int { if ($this->ok()) { $x = 1; } if ($this->ok()) { return $x; } return 0; }
 public function f(string $f): int { if (!str_contains($f, '*')) { $x = 1; } else { echo 1; } if (str_contains($f, '*')) { return 0; } return $x; }
 public function g(array $a): int { if (isset($a['x'])) { $x = 1; } if (isset($a['x'])) { return $x; } return 0; }
 public function h(array $a): int { if (is_dir('/x')) { $x = 1; } rmdir('/x'); if (is_dir('/x')) { return $x; } return 0; }
 public function i(array $a): int { foreach ($a as $v) { if (rand()) { $x = 1; } if (rand()) { return $x; } } return 0; }
 public function j(string $f): int { if (str_contains($f, '*')) { $f = 'x'; $x = 1; } if (str_contains($f, '*')) { return $x; } return 0; }
}
