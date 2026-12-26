<?php

namespace Shop;

$drawer = new Drawer();
if (!$drawer->isShut()) {
    $drawer->push(PHP_INT_SIZE);
    $shut = $drawer->isShut();
}
