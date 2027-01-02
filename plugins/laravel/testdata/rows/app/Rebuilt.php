<?php

namespace App;

use Illuminate\Database\Eloquent\Model;

final class Rebuilt extends Model
{
    public function newQuery()
    {
        return (new Listing())->newQuery();
    }
}
