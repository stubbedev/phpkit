<?php

namespace Resting;

function makes()
{
    return new class extends Popular {
        protected function name()
        {
            return 17;
        }
    };
}
