<?php

namespace Answering;

function labelled(Basket $basket): int
{
    $basket->label = 'label';
    $basket->add('item');

    return \strlen($basket->label);
}
