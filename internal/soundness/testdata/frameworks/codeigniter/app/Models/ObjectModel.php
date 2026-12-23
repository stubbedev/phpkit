<?php

namespace App\Models;

use App\Entities\Article;
use CodeIgniter\Model;

class ObjectModel extends Model
{
    protected $table = 'articles';
    protected $returnType = 'object';
    protected $allowedFields = ['title', 'body'];
}
