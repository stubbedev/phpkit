<?php
namespace Concatenatedmixed;
use function PHPStan\dumpType;
function f($m): void { dumpType($m . 'y'); dumpType($m . '0'); dumpType('0' . $m); }
