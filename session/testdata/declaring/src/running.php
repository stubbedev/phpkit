<?php

namespace Shape;

define('ORDERED', 1);
include __DIR__ . '/early.php';

function running()
{
    return [\ORDERED];
}
