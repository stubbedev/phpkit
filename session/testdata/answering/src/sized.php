<?php

namespace Answering;

interface Sized
{
    public function size(): int;
}

function sized(): Sized
{
    /* sized */
    return new class implements Sized {
        public function size(): int
        {
            /* size */
            return 1;
        }
    };
}
