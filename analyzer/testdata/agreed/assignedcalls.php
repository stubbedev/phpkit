<?php
namespace Agreed\Assignedcalls;
class P {
 function g(string $k): ?string { return null; }
 function h(): ?string { return null; }
 function a(string $k, self $o): void {
  if ($x = $o->g($k)) { \Agreed\shown($o->g($k)); } else { \Agreed\shown($o->g($k)); }
 }
 function b(string $k, self $o): void {
  if ($x = $o->h()) { \Agreed\shown($o->h()); } else { \Agreed\shown($o->h()); }
 }
 function c(string $k, self $o): void {
  while ($x = $o->g($k)) { $k = $x; }
  \Agreed\shown($o->g($k));
 }
 function d(string $k, self $o): void {
  while ($o->g($k)) { $k .= 'a'; }
  \Agreed\shown($o->g($k));
 }
 function e(string $k, self $o): void {
  while ($x = $o->h()) { $k = $x; }
  \Agreed\shown($o->h());
  if (!$o->h()) { return; }
  \Agreed\shown($o->h());
 }
}
