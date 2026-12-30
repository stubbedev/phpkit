<?php

namespace App;

const USER_LIMIT = 9;

function user(): User
{
    return new User();
}

$guest = new class { public function user(): void {} };
