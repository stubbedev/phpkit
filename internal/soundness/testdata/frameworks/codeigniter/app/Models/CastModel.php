<?php

namespace App\Models;

use App\Entities\Article;
use CodeIgniter\Model;

class CastModel extends Model
{
    protected $table = 'articles';
    protected $returnType = 'array';
    protected $allowedFields = ['title', 'body'];
    protected array $casts = ['id' => 'int', 'published' => 'bool', 'rating' => '?float', 'options' => 'json', 'flags' => 'json-array', 'labels' => 'csv', 'website' => 'uri', 'created_at' => '?datetime'];
}
