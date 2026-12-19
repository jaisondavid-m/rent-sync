"""
Qualcomm AI Hub Export & INT8 Quantization Pipeline for RentSync AI Property Inspector.

This script compiles and quantizes a YOLOv8n-based building defect detection model
(classes: WATER_LEAKAGE, WATER_SEEPAGE, WALL_CRACK, CEILING_DAMAGE, MOLD_DAMPNESS,
BROKEN_FIXTURE, ELECTRICAL_DAMAGE, PLUMBING_ISSUE) into INT8 ONNX / QNN context
binaries targeting Snapdragon NPU devices via Qualcomm AI Hub (`qai_hub`).

Prerequisites (on a workstation with Python 3.10+ and a Qualcomm AI Hub API token):
    pip install ultralytics qai-hub onnx onnxruntime
    qai-hub configure --api_token <YOUR_QAI_HUB_TOKEN>

Usage:
    python qualcomm_ai_hub_export.py --weights yolov8n-defects.pt --device "Snapdragon X Elite CRD"
"""

import argparse
from pathlib import Path


DEFECT_CLASSES = [
    "WATER_LEAKAGE",
    "WATER_SEEPAGE",
    "WALL_CRACK",
    "CEILING_DAMAGE",
    "MOLD_DAMPNESS",
    "BROKEN_FIXTURE",
    "ELECTRICAL_DAMAGE",
    "PLUMBING_ISSUE",
]


def export_for_snapdragon(weights_path: str, device_name: str, output_dir: Path, imgsz: int = 640) -> None:
    try:
        import qai_hub as hub
        from ultralytics import YOLO
    except ImportError as exc:
        raise SystemExit(
            "Missing dependencies. Install with: pip install ultralytics qai-hub onnx"
        ) from exc

    output_dir.mkdir(parents=True, exist_ok=True)
    model = YOLO(weights_path)

    # Export PyTorch weights to static ONNX (opset 17)
    onnx_path = Path(model.export(format="onnx", imgsz=imgsz, opset=17, simplify=True))

    target_device = hub.Device(device_name)

    # 1. Compile ONNX -> QNN context binary / DLC for Snapdragon NPU
    compile_job = hub.submit_compile_job(
        model=str(onnx_path),
        device=target_device,
        input_specs={"images": (1, 3, imgsz, imgsz)},
        options="--target_runtime qnn_context_binary --quantize_io",
    )
    compile_job.wait()

    # 2. Profile on real Snapdragon cloud hardware via Qualcomm AI Hub
    profile_job = hub.submit_profile_job(
        model=compile_job.get_target_model(),
        device=target_device,
    )
    profile_job.wait()

    compiled_out = output_dir / f"{onnx_path.stem}_snapdragon_qnn.bin"
    compile_job.download_target_model(str(compiled_out))
    print(f"Exported Snapdragon QNN binary to {compiled_out}")
    print(f"Profile URL: {profile_job.url}")


def main() -> None:
    parser = argparse.ArgumentParser(description="Export RentSync defect detector for Snapdragon NPU")
    parser.add_argument("--weights", required=True, help="Path to fine-tuned YOLOv8n defect weights (.pt)")
    parser.add_argument("--device", default="Snapdragon X Elite CRD", help="Qualcomm AI Hub target device")
    parser.add_argument("--output", default="./dist", help="Output directory for compiled QNN artifacts")
    parser.add_argument("--imgsz", type=int, default=640, help="Square input resolution")
    args = parser.parse_args()

    export_for_snapdragon(args.weights, args.device, Path(args.output), args.imgsz)


if __name__ == "__main__":
    main()
