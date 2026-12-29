<?php
declare(strict_types=1);
namespace App\Models;
use Illuminate\Database\Eloquent\Model;

final class Reservation extends Model
{
    protected $primaryKey = 'request_id';
    public $incrementing = false;
    protected $keyType = 'string';
    public $timestamps = false;
    protected $fillable = ['request_id','sku','quantity'];
    protected $casts = ['quantity' => 'integer'];
}
