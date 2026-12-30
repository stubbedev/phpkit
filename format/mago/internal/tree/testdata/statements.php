<html>
<?php
# hash
// line ?>
<?= $a, 1 ?><?php
/** doc */
if ($a) echo 1; elseif ($b) { } else if ($c) return; else ;
if ($a): ?>
text
<?php elseif ($b): f(); else: g(); endif;
if ($a): elseif ($b): else: endif;
switch ($a) { case 1: case 2; break; default: continue 2; }
switch ($a): ?>
<?php case 1: endswitch ?><?php
switch ($a) {; default: }
while ($a) $b++;
while ($a): --$b; endwhile;
do { } while (1);
for ($i = 0, $j = 1; $i < 1, $j; $i++, $j--) ;
for (;;): endfor;
foreach ($a as $b) {}
foreach ($a as $k => &$v): endforeach;
foreach ($a as [$x, 'k' => $y]) break 1;
try { } catch (A | B $e) { } catch (C) { } finally { }
try { } finally { }
declare(ticks=1) { }
declare(ticks=1): endDeclare;
goto end;
end:
unset($a, $b[1],);
{ ; }
#[A] fn() => 1;
#[A] static function () { };
function () { };
static fn() => 1;
readonly(1);
static::go();
namespace\call();
exit; die; exit(1); die(); exit(...);
return 1 ?>

tail
