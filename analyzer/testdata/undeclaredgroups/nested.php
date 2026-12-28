<?php

namespace Undeclared\Groups;

function nestedAsks()
{
    $inner = inner(3);
    $asked = (new Seller())->asked();
    $raises = raises(3);
}
