<?php

namespace Undeclared\Bound;

final class Row
{
    private $a = 0;
    private $b = 0;
    private $c = 0;
    private $d = 0;
    private $e = 0;
    private $f = 0;
    private $g = 0;
    private $h = 0;
    private $i = 0;

    public function fetch(\mysqli_stmt $statement, \PDOStatement $rows, $oci)
    {
        mysqli_stmt_bind_result($statement, $this->a);
        $statement->bind_result($this->b);
        $rows->bindColumn(1, $this->c);
        $rows->bindParam(1, $this->d);
        oci_bind_by_name($oci, ':e', $this->e);
        oci_define_by_name($oci, 'F', $this->f);
        oci_bind_array_by_name($oci, ':g', $this->g, 1);
        ocibindbyname($oci, ':h', $this->h);
        ocidefinebyname($oci, 'I', $this->i);
    }

    public function read()
    {
        $a = $this->a;
        $b = $this->b;
        $c = $this->c;
        $d = $this->d;
        $e = $this->e;
        $f = $this->f;
        $g = $this->g;
        $h = $this->h;
        $i = $this->i;
    }
}
