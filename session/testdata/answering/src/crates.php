<?php

namespace Answering;

function crated(Crate $crate): int
{
    $crate->label = 'label';
    $crate->note = 'note';
    $crate->add('item');

    return \strlen($crate->label) + \strlen($crate->note);
}
