<?php

namespace Shape;

function doubled() { return 1; }
define('Shape\\DOUBLED', 1);

function doubling()
{
    return [doubled(), DOUBLED];
}
