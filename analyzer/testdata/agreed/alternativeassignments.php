<?php
namespace Agreed\Alternativeassignments;
class L1 { function t(): ?L1 { return null; } } class L2 { function t(): L1 { return new L1; } }
class V {
  function o1(mixed $v): void { if ($v instanceof L1 && $tag = $v) { \Agreed\shown($tag); } }
  function o2(mixed $v, bool $b): void { if ($b || $tag = $v) { echo $tag; } }
  function o3(mixed $v, bool $b): void { if (($b && $tag = 5) || (!$b && $tag = 6)) { \Agreed\shown($tag); } }
  function o4(mixed $v, bool $b, bool $c): void { if (($b && $tag = 5) || ($c && ($tag = 6))) { \Agreed\shown($tag); } }
  function o5(mixed $v, bool $b, bool $c): void { if (($b && ($tag = rand())) || ($c && ($tag = rand()) !== 5)) { \Agreed\shown($tag); } }
  function o6(mixed $v): void { if (($v instanceof L1 && $tag = $v) || ($v instanceof L2 && $tag = $v->t())) { \Agreed\shown($tag); } }
  function o7(bool $b): void { if (!$b || !($tag = rand())) { return; } \Agreed\shown($tag); }
}
