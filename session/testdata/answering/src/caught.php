<?php

namespace Answering;

function caught(Basket $basket): int
{
    $basket->label = 'label';
    try {
        $basket->add('item');
    } catch (\Exception) {
        return \strlen($basket->label);
    }

    return 0;
}

function shared(Basket $basket, Basket $other): int
{
    $basket->label = 'label';
    $shared = $basket;
    $other->add('item');

    return \strlen($shared->label);
}
