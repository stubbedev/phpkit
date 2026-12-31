<?php

namespace ReadBefore;

$name = $argc;
$filled = ['in' => ['x' => 1, 'y' => new Ending()]];
Ending::$ended = 0;
$filled['in'][$name] = 2;
echo Ending::$ended;
