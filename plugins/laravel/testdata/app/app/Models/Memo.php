<?php

namespace App\Models;

use App\Collections\TagCollection;
use Illuminate\Database\Eloquent\Attributes\CollectedBy;
use Illuminate\Database\Eloquent\Model;

#[CollectedBy(collectionClass: TagCollection::class)]
class Memo extends Model
{
}
