<?php
namespace Strict\Issetorder;
function assigned(?string $name, array $b): void { if (isset($b[$name = "x"], $name)) { echo $name; } }
