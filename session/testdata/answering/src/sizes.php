<?php

namespace Answering;

function sizes(Sized $sized, Basket $basket): int
{
    $basket->label = 'label';
    $sized->size();

    return \strlen($basket->label) + sized()->size();
}
