<?php
namespace Agreed\Looseequality;
function n1(?string $c): void { if ($c == null) { \Agreed\shown($c); } }
function n2(?array $a): void { if ($a == []) { \Agreed\shown($a); } else { \Agreed\shown($a); } }
function n3(?string $c): void { if ($c == 'a') { \Agreed\shown($c); } else { \Agreed\shown($c); } }
function n4(mixed $x): void { if ($x == '') {  } else {  } }
function n5(?int $i): void { if ($i == 1) { \Agreed\shown($i); } else { \Agreed\shown($i); } }
function n6(?string $c): void { if ($c == '0') {  } else {  } }
function n7(string|int|null $m): void { if ($m == '') { \Agreed\shown($m); } else { \Agreed\shown($m); } }
function n8(?object $o): void { if ($o == null) { \Agreed\shown($o); } else { \Agreed\shown($o); } }
