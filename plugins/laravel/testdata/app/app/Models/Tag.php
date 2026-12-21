<?php
namespace App\Models;

use App\Collections\TagCollection;
use Illuminate\Database\Eloquent\Model;

class Tag extends Model
{
    public function newCollection(array $models = []): TagCollection
    {
        return new TagCollection($models);
    }
}
