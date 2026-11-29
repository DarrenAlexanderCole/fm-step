// FM-STEP: audio inputs, the device side (0.9.31, original code). See audioin.h.
#pragma once

static int FindCardByName(const char* key) {
  FILE* f = fopen("/proc/asound/cards", "r");
  if (!f) return -1;
  char line[256];
  int card = -1;
  while (fgets(line, sizeof(line), f))
    if (strstr(line, key) && sscanf(line, " %d", &card) == 1) break;
  fclose(f);
  return card;
}

// opens a capture device: stereo, S32 if it can (else S24 / S16), at want_rate
// if it can (else what it offers). Returns fd, fills fmt / bytes / rate / ch / period.
static int InOpen(const char* dev, unsigned want_rate, int* fmt_out, int* bps_out, unsigned* rate_out, unsigned* ch_out,
                  unsigned* period_out, char* info, size_t infosz) {
  int fd = open(dev, O_RDONLY | O_NONBLOCK);
  if (fd < 0) { snprintf(info, infosz, "open %s: %s", dev, strerror(errno)); return -1; }
  snd_pcm_hw_params hw;
  Any(&hw);
  if (ioctl(fd, SNDRV_PCM_IOCTL_HW_REFINE, &hw) < 0) { snprintf(info, infosz, "refine: %s", strerror(errno)); close(fd); return -1; }
  const int fmts[] = {SNDRV_PCM_FORMAT_S32_LE, SNDRV_PCM_FORMAT_S24_LE, SNDRV_PCM_FORMAT_S16_LE};
  const int bps_of[] = {4, 4, 2};
  int fi = -1;
  snd_mask* fm = Mask(&hw, SNDRV_PCM_HW_PARAM_FORMAT);
  for (int i = 0; i < 3 && fi < 0; ++i) if (fm->bits[fmts[i] >> 5] & (1u << (fmts[i] & 31))) fi = i;
  snd_interval* ci = Ival(&hw, SNDRV_PCM_HW_PARAM_CHANNELS);
  snd_interval* ri = Ival(&hw, SNDRV_PCM_HW_PARAM_RATE);
  unsigned ch = (ci->min <= 2 && ci->max >= 2) ? 2 : ci->min;
  unsigned rate = (ri->min <= want_rate && ri->max >= want_rate) ? want_rate : ri->min;
  if (fi < 0 || ch < 1 || ch > 8 || rate < 8000 || rate > 192000) {
    snprintf(info, infosz, "unsupported fmt=%d ch=%u-%u rate=%u-%u", fi, ci->min, ci->max, ri->min, ri->max);
    close(fd); return -1;
  }
  Any(&hw);
  SetMask(&hw, SNDRV_PCM_HW_PARAM_ACCESS, SNDRV_PCM_ACCESS_RW_INTERLEAVED);
  SetMask(&hw, SNDRV_PCM_HW_PARAM_FORMAT, fmts[fi]);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_CHANNELS, ch);
  SetInt(&hw, SNDRV_PCM_HW_PARAM_RATE, rate);
  if (rate == 48000) { SetInt(&hw, SNDRV_PCM_HW_PARAM_PERIOD_SIZE, 240); SetInt(&hw, SNDRV_PCM_HW_PARAM_PERIODS, 4); }
  // 0.9.34: the USB gadget offered 32-frame periods (a wake-up every 0.7 ms,
  // lined up with the USB-C output's 48 every 6.5 ms: the clicks came that
  // often). Ask for 4 x 92 (its whole 368-frame buffer).
  else if (rate == 44100) { SetInt(&hw, SNDRV_PCM_HW_PARAM_PERIOD_SIZE, 92); SetInt(&hw, SNDRV_PCM_HW_PARAM_PERIODS, 4); }
  if (ioctl(fd, SNDRV_PCM_IOCTL_HW_PARAMS, &hw) < 0) {
    // the codec may want other period sizes: let it choose
    Any(&hw);
    SetMask(&hw, SNDRV_PCM_HW_PARAM_ACCESS, SNDRV_PCM_ACCESS_RW_INTERLEAVED);
    SetMask(&hw, SNDRV_PCM_HW_PARAM_FORMAT, fmts[fi]);
    SetInt(&hw, SNDRV_PCM_HW_PARAM_CHANNELS, ch);
    SetInt(&hw, SNDRV_PCM_HW_PARAM_RATE, rate);
    if (ioctl(fd, SNDRV_PCM_IOCTL_HW_PARAMS, &hw) < 0) { snprintf(info, infosz, "hw_params: %s", strerror(errno)); close(fd); return -1; }
  }
  unsigned period = Ival(&hw, SNDRV_PCM_HW_PARAM_PERIOD_SIZE)->min;
  unsigned buffer = Ival(&hw, SNDRV_PCM_HW_PARAM_BUFFER_SIZE)->min;
  period = std::max(32u, std::min(period, 4096u));
  snd_pcm_sw_params sw;
  memset(&sw, 0, sizeof(sw));
  sw.avail_min = period;
  sw.xfer_align = 1;
  sw.start_threshold = 1;
  sw.stop_threshold = buffer;
  sw.proto = SNDRV_PCM_VERSION;
  ioctl(fd, SNDRV_PCM_IOCTL_SW_PARAMS, &sw);
  if (ioctl(fd, SNDRV_PCM_IOCTL_PREPARE) < 0) { snprintf(info, infosz, "prepare: %s", strerror(errno)); close(fd); return -1; }
  ioctl(fd, SNDRV_PCM_IOCTL_START);
  *fmt_out = fmts[fi]; *bps_out = bps_of[fi]; *rate_out = rate; *ch_out = ch; *period_out = period;
  snprintf(info, infosz, "%s fmt=%d ch=%u rate=%u period=%u buffer=%u", dev, fmts[fi], ch, rate, period, buffer);
  return fd;
}

static float InSample(const unsigned char* p, int fmt) {
  if (fmt == SNDRV_PCM_FORMAT_S16_LE) return (int16_t)(p[0] | p[1] << 8) / 32768.0f;
  int32_t v = (int32_t)(p[0] | p[1] << 8 | p[2] << 16 | (uint32_t)p[3] << 24);
  if (fmt == SNDRV_PCM_FORMAT_S24_LE) { v <<= 8; }  // 24 bits in the low 3 bytes
  return v / 2147483648.0f;
}

// capture thread for one device: idx 1 = codec (REAR / MIC), 3 = USB gadget
static void* InThread(void* arg) {
  const int idx = (int)(intptr_t)arg;
  InDev* d = g_in_dev[idx];
  { sched_param sp; sp.sched_priority = kPrioIo; pthread_setschedparam(pthread_self(), SCHED_FIFO, &sp); }  // 0.9.33, 0.9.36
  int fd = -1, fmt = 0, bps = 4;
  unsigned rate = 0, ch = 2, period = 240;
  unsigned char* buf = nullptr;
  long retry_at = 0;
  int last_state = -9;
  long zrun = 0;  // 0.9.35: digital silence in a row (holes in what the device sends)
  auto set_state = [&](int s, const char* why) {
    d->state.store(s);
    if (s != last_state) {
      last_state = s;
      printf("INSTATE %d %s %s\n", idx, s == 1 ? "data" : s == 2 ? "waiting" : s == 0 ? "closed" : "failed", why);
      fflush(stdout);
    }
  };
  while (!g_quit.load()) {
    const int src = g_in_src.load();
    const bool want = g_in_act.load() && InDevIndex(src) == idx;
    if (!want) {
      if (fd >= 0) { ioctl(fd, SNDRV_PCM_IOCTL_DROP); close(fd); fd = -1; set_state(0, ""); }
      usleep(50000);
      continue;
    }
    if (fd < 0) {
      if (NowUs() < retry_at) { usleep(50000); continue; }
      int card = idx == 3 ? FindCardByName("UAC2") : FindCardByName("I2S");
      char dev[64];
      snprintf(dev, sizeof(dev), "/dev/snd/pcmC%dD0c", card < 0 ? 0 : card);
      if (card < 0) { snprintf(g_in_info[idx], sizeof(g_in_info[idx]), "no card"); set_state(-1, g_in_info[idx]); retry_at = NowUs() + 2000000; continue; }
      fd = InOpen(dev, idx == 3 ? 44100 : 48000, &fmt, &bps, &rate, &ch, &period, g_in_info[idx], sizeof(g_in_info[idx]));
      if (fd < 0) { set_state(-1, g_in_info[idx]); retry_at = NowUs() + 2000000; continue; }
      delete[] buf;
      buf = new unsigned char[period * ch * bps];
      memset(d->ring, 0, sizeof(d->ring));  // 0.9.48: nothing left over from the last time
      g_in_flush.store(1);
      d->rate.store(rate);
      set_state(2, g_in_info[idx]);
    }
    pollfd p = {fd, POLLIN, 0};
    if (poll(&p, 1, 200) <= 0) { if (d->state.load() == 1) set_state(2, "no data"); continue; }
    snd_xferi x;
    x.result = 0;
    x.buf = buf;
    x.frames = period;
    if (ioctl(fd, SNDRV_PCM_IOCTL_READI_FRAMES, &x) < 0) {
      if (errno == EPIPE) { g_in_xruns++; ioctl(fd, SNDRV_PCM_IOCTL_PREPARE); ioctl(fd, SNDRV_PCM_IOCTL_START); continue; }
      if (errno == EAGAIN || errno == EINTR) continue;
      snprintf(g_in_info[idx], sizeof(g_in_info[idx]), "read: %s", strerror(errno));
      close(fd); fd = -1; set_state(-1, g_in_info[idx]); retry_at = NowUs() + 1000000;
      continue;
    }
    unsigned w = d->w.load(std::memory_order_relaxed);
    g_in_frames += x.result;
    const bool raw = g_in_raw_on.load(std::memory_order_relaxed) == idx;
    long rn = g_in_raw_n.load(std::memory_order_relaxed);
    for (long i = 0; i < x.result; ++i) {
      const unsigned char* f = buf + i * ch * bps;
      float l = InSample(f, fmt), r = ch > 1 ? InSample(f + bps, fmt) : l;
      if (l == 0.0f && r == 0.0f) ++zrun;
      else {
        if (zrun >= 64 && zrun <= 4096) { g_in_gapf += zrun; g_in_gaps++; }
        zrun = 0;
      }
      if (raw && rn < kInRawMax) {  // 0.9.34: what the device delivered, untouched
        g_in_raw[2 * rn] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, l)) * 32767.0f);
        g_in_raw[2 * rn + 1] = (int16_t)lrintf(std::max(-1.0f, std::min(1.0f, r)) * 32767.0f);
        ++rn;
      }
      unsigned k = (w & (kInRing - 1)) * 2;
      d->ring[k] = l;
      d->ring[k + 1] = r;
      ++w;
    }
    d->w.store(w, std::memory_order_release);
    if (raw) g_in_raw_n.store(rn, std::memory_order_release);
    if (x.result > 0) set_state(1, "");
  }
  if (fd >= 0) close(fd);
  delete[] buf;
  return nullptr;
}

static void InInit() {
  const float eq0[6] = {0.5f, 0.5f, 0.5f, 0.5740f, 0.5f, 0.5283f};  // low mid high gains; low, mid, high freqs
  for (int k = 0; k < 6; ++k) g_ineq[k].store(eq0[k]);
  for (int i : {1, 3}) {
    g_in_dev[i] = new InDev();
    g_in_dev[i]->rs.Init(1.0, kBlock);
    g_in_dev[i]->rs.kp = 0.05;   // 0.9.35: 0.9.34 could only pull 0.2 %; the iPhone sent 0.4 % less
    g_in_dev[i]->rs.lim = 0.02;  // than 44.1 kHz, so the ring ran down to nothing (in_fill 5..)
  }
  g_in_raw = (int16_t*)calloc(kInRawMax * 2, sizeof(int16_t));
}

