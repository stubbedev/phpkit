<?php

namespace App;

class Loaded
{
}

if (!\class_exists(Perhaps::class)) {
    class Perhaps
    {
    }
}

class_alias(User::class, 'App\Person');
