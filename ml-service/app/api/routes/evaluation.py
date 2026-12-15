from fastapi import APIRouter, HTTPException, Request
from fastapi.responses import FileResponse

from app.services.evaluation_service import EvaluationService


router = APIRouter(tags=["Evaluation"])


@router.get(
    "",
    summary="Get model evaluation report",
)
def get_evaluation_report(request: Request):
    evaluation_service: EvaluationService | None = getattr(
        request.app.state,
        "evaluation_service",
        None,
    )

    if evaluation_service is None:
        raise HTTPException(
            status_code=503,
            detail="Evaluation service is not initialized",
        )

    try:
        return evaluation_service.get_report()

    except (OSError, ValueError, KeyError) as exc:
        raise HTTPException(
            status_code=500,
            detail="Evaluation reports are unavailable or invalid",
        ) from exc


@router.get(
    "/feature-importance",
    response_class=FileResponse,
    summary="Get Random Forest feature importance image",
)
def get_feature_importance(request: Request):
    evaluation_service: EvaluationService | None = getattr(
        request.app.state,
        "evaluation_service",
        None,
    )

    if evaluation_service is None:
        raise HTTPException(
            status_code=503,
            detail="Evaluation service is not initialized",
        )

    image_path = evaluation_service.feature_importance_path

    if not image_path.is_file():
        raise HTTPException(
            status_code=404,
            detail="Feature importance image not found",
        )

    return FileResponse(
        path=image_path,
        media_type="image/png",
        filename="feature_importance_random_forest.png",
    )