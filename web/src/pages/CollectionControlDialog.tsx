import { useState } from "react";
import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControlLabel,
  MenuItem,
  Stack,
  Switch,
  TextField,
  Typography,
} from "@mui/material";
import { useMutation } from "@tanstack/react-query";
import { put, type Site } from "../api/client";
import { useConfirm } from "../components/ConfirmDialog";
import {
  COLLECTION_FEATURES,
  DEFAULT_CONTROL,
  SAMPLE_RATES,
  confirmationFor,
  type CollectionControl,
} from "./collectionControl";

export default function CollectionControlDialog({
  site,
  close,
  saved,
}: {
  site: Site;
  close(): void;
  saved(): Promise<void>;
}) {
  const current = site.collection_control || DEFAULT_CONTROL;
  const [control, setControl] = useState<CollectionControl>(current);
  const confirm = useConfirm();
  const save = useMutation({
    meta: { successMessage: "수집 설정을 저장했습니다." },
    mutationFn: () =>
      put(`/api/v1/sites/${site.site_id}/collection-control`, control),
    onSuccess: saved,
  });
  const submit = async () => {
    const description = confirmationFor(current, control);
    if (
      description &&
      !(await confirm({
        title: control.collection_enabled
          ? "수집하는 방문자를 줄일까요?"
          : `${site.name}의 수집을 중지할까요?`,
        description,
        confirmLabel: control.collection_enabled ? "줄이기" : "수집 중지",
      }))
    )
      return;
    save.mutate();
  };
  const rates = SAMPLE_RATES.includes(control.sample_rate)
    ? SAMPLE_RATES
    : [...SAMPLE_RATES, control.sample_rate].sort((a, b) => b - a);
  const unchanged =
    JSON.stringify({ ...current, disabled_features: [...current.disabled_features].sort() }) ===
    JSON.stringify({ ...control, disabled_features: [...control.disabled_features].sort() });
  return (
    <Dialog open onClose={close} fullWidth maxWidth="sm">
      <DialogTitle>수집 제어 · {site.name}</DialogTitle>
      <DialogContent>
        <Stack spacing={2.5} pt={0.5}>
          <Typography variant="body2" color="text.secondary">
            서비스를 다시 배포하지 않고 바꿉니다. 서버에는 저장 즉시(인스턴스가
            여럿이면 15초 안에) 적용되고, 열려 있는 페이지의 트래커는 다음 전송
            때 따릅니다.
          </Typography>
          <Box>
            <FormControlLabel
              control={
                <Switch
                  checked={control.collection_enabled}
                  onChange={(event) =>
                    setControl({
                      ...control,
                      collection_enabled: event.target.checked,
                    })
                  }
                />
              }
              label={control.collection_enabled ? "수집 중" : "수집 중지"}
            />
            <Typography variant="caption" color="text.secondary" display="block">
              다시 켜면 멈춰 있던 브라우저는 10분 안에 돌아옵니다.
            </Typography>
          </Box>
          <TextField
            select
            label="수집할 방문자 비율"
            value={control.sample_rate}
            disabled={!control.collection_enabled}
            onChange={(event) =>
              setControl({ ...control, sample_rate: Number(event.target.value) })
            }
            helperText="방문자 단위로 고르므로 한 사람의 여정은 전부 남거나 전부 빠집니다. 비율을 높이면 기존 방문자는 그대로 남습니다."
          >
            {rates.map((rate) => (
              <MenuItem key={rate} value={rate}>
                {rate === 100 ? "100% · 모두" : `${rate}%`}
              </MenuItem>
            ))}
          </TextField>
          <Box>
            <Typography fontWeight={700} variant="body2">
              자동 수집 항목
            </Typography>
            <Typography variant="caption" color="text.secondary">
              끈 항목만 멈춥니다. 설치 코드에서 꺼 둔 항목은 여기서 켜지지 않고,
              Page View와 세션은 끌 수 없습니다.
            </Typography>
            <Box
              sx={{
                mt: 1,
                display: "grid",
                gridTemplateColumns: { xs: "1fr", sm: "1fr 1fr" },
                gap: 1,
              }}
            >
              {COLLECTION_FEATURES.map((feature) => (
                <FormControlLabel
                  key={feature.key}
                  disabled={!control.collection_enabled}
                  control={
                    <Switch
                      size="small"
                      checked={!control.disabled_features.includes(feature.key)}
                      onChange={(event) =>
                        setControl({
                          ...control,
                          disabled_features: event.target.checked
                            ? control.disabled_features.filter(
                                (key) => key !== feature.key,
                              )
                            : [...control.disabled_features, feature.key],
                        })
                      }
                    />
                  }
                  label={
                    <Box>
                      <Typography variant="body2">{feature.label}</Typography>
                      <Typography variant="caption" color="text.secondary">
                        {feature.help}
                      </Typography>
                    </Box>
                  }
                />
              ))}
            </Box>
          </Box>
          <Alert severity="info">
            바꾼 시점은 Change Calendar와 감사 로그에 남고, 이 사이트의 모든
            화면에 안내가 표시됩니다.
          </Alert>
          {save.error && (
            <Alert severity="error">
              수집 설정을 저장하지 못했습니다. 바뀐 것은 없습니다.{" "}
              {save.error.message}
            </Alert>
          )}
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button onClick={close}>취소</Button>
        <Button
          variant="contained"
          disabled={unchanged || save.isPending}
          onClick={submit}
        >
          저장
        </Button>
      </DialogActions>
    </Dialog>
  );
}
