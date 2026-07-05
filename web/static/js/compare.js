let cart = [];

function refreshCartCounts() {
  const countEls = document.getElementsByClassName("cart-count");
  for (let el of countEls) {
    el.textContent = `(${cart.length}/3)`;
  }
}

function addToCart(id) {
  if (cart.length >= 3) {
    alert("You can compare a maximum of 3 items at a time.");
    return;
  }

  if (cart.includes(id)) {
    alert("You've already added this car!");
    return;
  }

  cart.push(id);
  renameButtons(id, "Remove")
  updateCart();
  refreshCartCounts()
}

function removeFromCart(id) {
  cart = cart.filter((c) => c !== id);

  renameButtons(id, "Add")
  updateCart();
  refreshCartCounts()
}

function updateCart() {
  if (document.getElementById("cart").textContent.trim().length > 1) {
    htmx.ajax("GET", "/cart", {
      target: "#cart",
      values: { ids: cart.join(",") },
    });
  }
}

function toggleCart(id) {
  if (cart.includes(id)) {
    removeFromCart(id);
  } else {
    addToCart(id);
  }
}

function compareCart() {
  if (cart.length < 2) {
    alert('You need atleast 2 cars to compare.');
    return;
  }
  history.pushState(null, '', `/compare?ids=${cart.join(',')}`);
  htmx.ajax('GET', '/compare', {target: '#compare-window', values: {ids: cart.join(',')}});
}

function renameButtons(id, text) {
  document.querySelectorAll(`[carID="${id}"]`).forEach(btn => {
    btn.textContent = text
    btn.classList.toggle('in-cart', text === 'Remove')
  })
}

function closeCompare() {
  document.getElementById('compare-window').innerHTML = '';
  history.replaceState(null, '', '/');
}

function viewDetails(id) {
  history.pushState(null, '', `details?id=${id}`)
  htmx.ajax('GET', '/details', {target: '#detail-window', values: {ids: id}})
}

function closeDetails() {
  document.getElementById('detail-window').innerHTML = '';
  history.replaceState(null, '', '/');
}
