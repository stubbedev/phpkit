<?php

namespace Extending;

function nested(): object
{
    return new class ([]) extends \RecursiveArrayIterator {
    };
}
