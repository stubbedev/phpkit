<?php
namespace Agreed\Matchtags;
class R { function m(string $s): array { if (preg_match_all("/(?<k>a)(b)?/", $s, $m) === false) { return []; }
  /** @var array{k: list<int>} $m */
  return $m; } }
