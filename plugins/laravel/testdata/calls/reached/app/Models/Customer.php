<?php

namespace App\Models;

use Illuminate\Database\Eloquent\Attributes\Boot;
use Illuminate\Database\Eloquent\Model;

class Customer extends Model
{
    #[Boot]
    public static function prepare(): void
    {
    }

    public function rename(): void
    {
    }
}
