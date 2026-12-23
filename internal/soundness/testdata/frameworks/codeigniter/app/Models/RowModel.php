<?php

namespace App\Models;

use App\Entities\Article;
use CodeIgniter\Model;

class RowModel extends Model
{
    protected $table = 'articles';
    protected $returnType = 'array';
    protected $allowedFields = ['title', 'body'];
}
