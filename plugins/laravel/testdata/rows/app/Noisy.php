<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

class Noisy extends Model
{
    public function toArray()
    {
        $this->client_id = [];

        return [];
    }

    public function getSizeAttribute(): int
    {
        $this->client_id = [];

        return 1;
    }

    public function owner()
    {
        $this->client_id = [];
    }
}
