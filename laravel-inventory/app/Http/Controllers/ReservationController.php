<?php
declare(strict_types=1);
namespace App\Http\Controllers;
use App\Services\ReservationProblem;
use App\Services\ReserveInventory;
use Illuminate\Http\JsonResponse;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Validator;

final class ReservationController
{
    public function __invoke(Request $request,ReserveInventory $service): JsonResponse
    {
        $input = Validator::make([
            'request_id'=>$request->header('Idempotency-Key'),
            'sku'=>$request->input('sku'),
            'quantity'=>$request->input('quantity'),
        ],[
            'request_id'=>['required','string','max:100','regex:/^[A-Za-z0-9._-]+$/D'],
            'sku'=>['required','string','max:64','regex:/^[A-Za-z0-9._-]+$/D'],
            'quantity'=>['required','integer','min:1','max:100000'],
        ])->validate();
        try {
            $result=$service->handle($input['request_id'],$input['sku'],(int)$input['quantity']);
            return response()->json($result->toArray(),$result->created?201:200);
        } catch (ReservationProblem $problem) {
            return response()->json(['error'=>$problem->getMessage()],$problem->status);
        }
    }
}
