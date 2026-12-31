<?php

namespace ReadBefore;

$name = 'x';
$filled = ['in' => ['x' => 1, 'y' => new Ending()]];
Ending::$ended = 0;
$filled['in'][$name] = 2;
echo Ending::$ended;
