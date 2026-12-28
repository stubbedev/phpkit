<?php

namespace Resting;

if (PHP_VERSION_ID > 1) {
    class Child extends Popular
    {
        protected function name()
        {
            return 'again';
        }
    }
}
