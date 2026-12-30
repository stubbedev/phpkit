<?php

namespace App;

if (!\function_exists("App\\later")) {
    function later(): void
    {
        greet();
    }
}
