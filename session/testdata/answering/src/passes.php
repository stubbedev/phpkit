<?php

namespace Answering;

function passes(Base $base, Heir $heir): void
{
    $base->takes('text');
    $heir->takes([]);
    echo 'after';
}
