<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class Hooked extends Model
{
    public int $size {
        get {
            $this->client_id = [];

            return 1;
        }
    }
}
