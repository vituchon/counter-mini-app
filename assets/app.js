var app = {
  counter: 0,
  soundAllowed: true,
};

function playClickSound() {
  if (!app.soundAllowed) {
    return;
  }
  const click = new Audio('/assets/click.mp3');
  click.currentTime = 0;
  click.play().catch(() => {});
}

function playResetSound() {
  if (!app.soundAllowed) {
    return;
  }
  const reset = new Audio('/assets/restart.mp3');
  reset.currentTime = 0;
  reset.play().catch(() => {});
}
