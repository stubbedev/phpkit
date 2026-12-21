<?php
namespace App\Models;

use App\Collections\TagCollection;
use Illuminate\Database\Eloquent\Attributes\CollectedBy;
use Illuminate\Database\Eloquent\Model;

#[CollectedBy(TagCollection::class)]
class Note extends Model
{
}
