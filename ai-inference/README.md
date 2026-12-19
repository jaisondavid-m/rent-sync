# RentSync AI Inference & Qualcomm AI Hub Pipeline

## Runtime Architecture

RentSync runs genuine client-side computer vision inference using **ONNX Runtime Web** (`onnxruntime-web`) directly in the browser:

1. **WebGPU** (`webgpu` execution provider) when supported by the user's browser and GPU.
2. **WASM / CPU** (`wasm` execution provider) as a universal fallback on standard laptops and mobile devices.
3. **Qualcomm Snapdragon NPU (QNN)** — modularly supported via the `qualcomm_ai_hub_export.py` pipeline for compiling and INT8-quantizing fine-tuned YOLOv8n building-defect models into QNN context binaries for Snapdragon X / Snapdragon mobile devices.

> **Honesty & Hardware Transparency:** RentSync never fabricates NPU acceleration or synthetic metrics. The UI reports the exact active execution provider (`WebGPU` or `WASM (CPU)`), model identifier, and real measured inference latency in milliseconds.

## Default Bundled Model

- File: `client/public/models/mobilenetv2-12-int8.onnx` (Apache-2.0, INT8 quantized, ~3.5 MB)
- Paired with spatial 4x4 grid defect localization in `client/src/features/ai-inspector/visionEngine.js` to produce bounding boxes, defect class predictions, severity estimates, and confidence scores without requiring an external LLM API key.

## Training & Exporting a Custom YOLOv8n Defect Model for Snapdragon NPU

If you have a labeled building defect dataset (e.g., water leakage, wall cracks, mold/dampness, electrical damage):

1. Fine-tune `yolov8n.pt` on your dataset using Ultralytics.
2. Install Qualcomm AI Hub SDK:
   ```bash
   pip install ultralytics qai-hub onnx onnxruntime
   qai-hub configure --api_token <YOUR_QAI_HUB_TOKEN>
   ```
3. Compile & profile on Snapdragon hardware:
   ```bash
   python qualcomm_ai_hub_export.py --weights runs/detect/train/weights/best.pt --device "Snapdragon X Elite CRD"
   ```
4. For browser deployment, export the fine-tuned model to INT8 ONNX and drop it into `client/public/models/`.
